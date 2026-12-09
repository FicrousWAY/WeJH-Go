# Step 1.2 attempt a1 — fixtures, differential runner and baseline gate

## What was built

| Component | Path | Purpose |
| --- | --- | --- |
| Fixture containers | `scripts/contract_env.sh` | MySQL 8.0 + 2× Redis 7 (digest-pinned, tmpfs, localhost-only) |
| Binary builds | `scripts/build_contract_bins.sh` | frozen legacy (git archive of 5e35679) and candidate, same `-tags=jsoniter -trimpath` |
| Harness | `tests/contract/harness` | side-by-side runner, stubs, comparison, snapshots, report |
| Scenarios | `tests/contract/scenarios/*.yaml` | 58 scenarios / 577 steps covering all 103 routes plus engine behavior |
| Fixtures | `tests/contract/fixtures/*.sql`, `files/` | synthetic users/config/themes/lost-and-found/supplies; images |
| Aggregate gate | `scripts/verify_legacy_equivalence.sh`, `make verify-legacy-equivalence` | builds, runs with `-require-full-coverage`, non-zero on any difference |
| Sensitivity proof | `scripts/perturbation_check.sh`, `make verify-harness-sensitivity` | 7 deliberate candidate changes must each be detected |

Comparison scope and the complete list of tolerated differences are in `doc/refactor/decisions.md` (D-004, D-005, D-006).

## Results

- `gate-run1/`: PASS — 58 scenarios, 577 steps, 0 failed, 0 lifecycle differences, 103/103 routes covered.
- `gate-run2/`: FAIL (identical binaries) — `ADM-040 / reset`: two Redis `session_*` entries with identical normalized key and value but different TTL were paired in arbitrary order. Root cause: harness sort tie. Fixed by ordering ties by PTTL and printing both full key/TTL lists on any Redis mismatch (see change log). Not a legacy or candidate difference; the run is retained as evidence.
- `gate-run3/` … `gate-run5/`: results recorded in the change log entry for 1.2-a1.
- Perturbation proof (`.refactor/runs/perturb1/summary.txt`, copied to `perturbation-summary.txt`): response msg, DB write, Redis TTL, external call, Cookie MaxAge, file content and HTTP status perturbations were all DETECTED; the working tree was never modified.

## Legacy behaviors pinned by the baseline (must be preserved, not fixed)

- NoRoute/NoMethod and CheckInit/CheckUninit all answer HTTP 200 `{code:200404,msg:"Not Found"}`; trailing slash redirects 301 (GET) / 307 (others).
- `CheckThemeExist(1,1)` rejects duplicate IDs; nested `binding:"required"` inside slices is not enforced.
- ZF 412/416 clear the stored ZF/OAuth password (`DelPassword`); the library route clears only the library password; the breaker opens only after >50 errors.
- Electricity consumption cache key ignores the campus; room cache is per campus.
- `page_size=0` on lost-and-found produces NaN/Inf → JSON render error → `{code:200500}` with HTTP 200.
- Upload panics (missing file, non-multipart, non-string image) → HTTP 500 empty body; deleting a notice with empty image fields removes an empty `./img` directory.
- Cancel-return / batch-return can update record status and then fail on UNSIGNED `stock`/`borrowed` underflow (partial writes, HTTP 200 `{code:200500}`).
- Supplies list arrays are built from a Go map (random order).

## Coverage gaps (not counted as passes)

| ID | Gap | Why | What would close it |
| --- | --- | --- | --- |
| G-1 | WeChat `Code2Session` success branches of `POST /api/user/login/wechat` and `POST /api/user/create/student/wechat` | the SDK calls `https://api.weixin.qq.com`; only the failure branch is reachable without a TLS-intercepting stub | run both binaries in a Linux container with a test CA (`SSL_CERT_FILE`) and a MITM stub for `api.weixin.qq.com` |
| G-2 | ~~external timeouts and transport errors~~ CLOSED (timeouts: reports/gaps-a1; dropped connections: reports/gaps-a2, LIF-002) | would slow the suite; only error codes/invalid bodies are covered | add delayed-stub scenarios (≥16 s) to a slow suite |
| G-3 | ~~periodic probe ticks and breaker recovery~~ CLOSED (reports/gaps-a2, LIF-001: opens after 51 errors → 200527, one 10 s probe tick restores) | | |
| G-4 | ~~graceful-shutdown timing~~ CLOSED (reports/gaps-a2, LIF-003/004: in-flight request finishes within the 5 s grace, exit 0 after ~2 s; longer request cut off at ~5 s, exit 0) | | |
| G-5 | concurrent requests / race behavior | sequential harness | targeted concurrency scenarios where needed by later migrations |
| G-6 | log output | not client-visible; formats will change with mygo logging | decide whether logs are part of the contract |
| G-7 | ~~memory session driver and encoding/json builds~~ CLOSED (encoding/json in 1.2-a2; memory driver in reports/gaps-a1: ref = cand on all 577 steps, and every legacy login fails with 200500 because memstore has no key) | fixtures use the redis driver and README build tags (Q-001) | rerun the gate with `BUILD_TAGS=` and a memory-session config |
| G-8 | production schema/data shapes | baseline schema comes from legacy AutoMigrate in a disposable DB (Q-002) | Step 4.1 with a sanitized production schema |
