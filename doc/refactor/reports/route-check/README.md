# Route check against the original repository (2026-12-12)

Reference: zjutjh/WeJH-Go `main` at 92391c7 (fetched 2026-12-12). The refactor's frozen reference was 5e35679; upstream
`main` has two commits after it (6c9d098 "feat: 新增校车配置发布接口", merged as PR #119 on 2026-11-04). Upstream `dev`
(10e0738) only changes funnel internals (ZF request hedging, load balancing), changes no route or controller, and is
not merged into `main`.

## Route inventory

- Upstream `main`: static 104 = runtime 104 (routes-upstream-main/). Refactored build: static 103 = runtime 103 (routes-candidate/, removed from the tree on 2026-12-30; see commit 6436d77).
- Comparison (compare-upstream-main.txt): the only difference is **`POST /api/admin/set/busconfig`**, present upstream
  and missing from the refactored build. The other 103 routes match in method, path, middleware order and handler chain.

## Every route called on both builds

`upstream-main-vs-candidate.txt` is the summary of a run of the full scenario suite plus tests/contract/scenarios-upstream (UPS-001) with the
upstream `main` binary (jsoniter tags, as the release build) as reference: 95 scenarios, 1173 steps, 7 differences,
all in UPS-001. Per-route table: routes.md (scripts/route_check_report.py).

| Result | Routes |
| --- | --- |
| Called, every step identical, successful call observed on both builds | 101 |
| Called, every step identical, success path unreachable offline (WeChat Code2Session, G-1, accepted in D-052) | 2: `POST /api/user/login/wechat`, `POST /api/user/create/student/wechat` |
| Missing from the refactored build | 1: `POST /api/admin/set/busconfig` |

What upstream does on `POST /api/admin/set/busconfig` (admin only, under the init and admin guards): 200503 without
session, 200502 for non-admins, 200501 for a missing body field or a URL that is not http/https with a host, otherwise
stores `busConfigUrlKey` and returns code 1; `GET /api/func/bus/config` then redirects to the new URL. The refactored
build returns 200404 for every one of those calls, so the follow-up redirect still points at the old URL (the one
difference on `GET /api/func/bus/config`).

Follow-up (D-055, same day): the route was ported and the reference moved to upstream main 92391c7. The UPS-001
scenario used here now lives in tests/contract/scenarios/10_admin.yaml as ADM-044 (with an extra 200500 step), and
tests/contract/scenarios-upstream was removed. Results after the port: doc/refactor/reports/upstream-sync/.
