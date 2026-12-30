package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 性能基准（-bench）：在接近真实的数据量下逐个接口测量一侧的开销。
// 每个接口记录：顺序请求的 p50/p95 延迟、并发请求的 p95 与吞吐，以及每次请求平均产生的
// MySQL 往返次数（Questions + Com_stmt_prepare）、InnoDB 读取行数、Redis 命令数、外部调用数和新建 MySQL 连接数。
// 往返与行数取自 MySQL/Redis 服务端计数器，与被测程序的实现无关，因此两侧可直接比较。

// benchUser 是压测学生：主键位于 users 表中部，按用户名全表扫描时的开销代表平均情况。
const benchUserFormat = "u%08d"

// benchCase 是一个被测接口。
type benchCase struct {
	Name  string
	Actor string
	Req   Request
}

// benchRow 是一个接口在一侧的测量结果。
type benchRow struct {
	Name     string  `json:"name"`
	Code     string  `json:"code"`
	P50ms    float64 `json:"p50ms"`
	P95ms    float64 `json:"p95ms"`
	ConcP95  float64 `json:"concP95ms"`
	RPS      float64 `json:"rps"`
	SQL      float64 `json:"sqlRoundTrips"`
	Rows     float64 `json:"rowsRead"`
	Redis    float64 `json:"redisCommands"`
	Upstream float64 `json:"upstreamCalls"`
	NewConns int64   `json:"newMySQLConnections"`
	Failed   int     `json:"failed"`
}

// benchOptions 是压测参数。
type benchOptions struct {
	Users, Seq, Conc, ConcTotal int
	Filter                      string
}

var benchCases = []benchCase{
	{"系统信息 /info", "", Request{Method: "POST", Path: "/api/info"}},
	{"公告 /announcement", "", Request{Method: "POST", Path: "/api/announcement"}},
	{"应用列表 /applist", "", Request{Method: "POST", Path: "/api/applist"}},
	{"密码登录 /user/login", "", Request{Method: "POST", Path: "/api/user/login", JSON: map[string]any{"username": "$USER", "password": "x"}}},
	{"会话登录 /user/login/session", "student", Request{Method: "POST", Path: "/api/user/login/session"}},
	{"用户信息 /user/info", "student", Request{Method: "POST", Path: "/api/user/info"}},
	{"主题偏好（写）/user/theme", "student", Request{Method: "POST", Path: "/api/user/theme", JSON: map[string]any{"theme": "dark"}}},
	{"自定义课程 /func/lesson/get", "student", Request{Method: "POST", Path: "/api/func/lesson/get", JSON: map[string]any{"term": "上", "year": "2025"}}},
	{"自定义首页 /func/home/get", "student", Request{Method: "GET", Path: "/api/func/home/get"}},
	{"主题列表 /func/theme/get", "student", Request{Method: "GET", Path: "/api/func/theme/get"}},
	{"通知 /func/information", "student", Request{Method: "GET", Path: "/api/func/information"}},
	{"失物招领 /func/lost", "student", Request{Method: "GET", Path: "/api/func/lost", Query: "page_num=1&page_size=10"}},
	{"借用记录 /supplies-borrow/borrow", "student", Request{Method: "GET", Path: "/api/func/supplies-borrow/borrow", Query: "campus=2&status=3"}},
	{"物资列表 /supplies-borrow/supplies", "student", Request{Method: "GET", Path: "/api/func/supplies-borrow/supplies", Query: "campus=2"}},
	{"课表 /func/zf/classtable", "student", Request{Method: "POST", Path: "/api/func/zf/classtable", JSON: map[string]any{"term": "上", "year": "2025"}}},
	{"校园卡余额 /func/card/balance", "student", Request{Method: "GET", Path: "/api/func/card/balance"}},
	{"电费余额 /func/electricity/balance", "student", Request{Method: "GET", Path: "/api/func/electricity/balance"}},
	{"低电量订阅（写）/electricity/subscription", "student", Request{Method: "POST", Path: "/api/func/electricity/subscription"}},
	{"管理端借用记录 /stuac/record", "stuac", Request{Method: "GET", Path: "/api/stuac/supplies-borrow/record", Query: "page_num=1&page_size=20&status=0&choice=0"}},
	{"管理端物资 /stuac/supplies", "stuac", Request{Method: "GET", Path: "/api/stuac/supplies-borrow/supplies", Query: "campus=2"}},
	{"管理端失物 /foru/lost", "foru", Request{Method: "GET", Path: "/api/foru/lost", Query: "page_num=1&page_size=10"}},
	{"管理端绑定状态 /admin/user/status", "admin", Request{Method: "GET", Path: "/api/admin/user/status", Query: "student_id=$USER"}},
	{"导出借用记录 /stuac/supplies-export", "stuac", Request{Method: "GET", Path: "/api/stuac/supplies-borrow/supplies-export", Query: "campus=3"}},
}

// benchDataSQL 生成大表数据；行数以 users 为基准按比例缩放。
func benchDataSQL(users int) []string {
	seq := func(n int) string {
		return fmt.Sprintf("WITH RECURSIVE s AS (SELECT 1 n UNION ALL SELECT n+1 FROM s WHERE n < %d) ", n)
	} // 生成 1..n 的序列
	u := "CONCAT('u', LPAD(n, 8, '0'))"
	pick := func(mod int) string { return fmt.Sprintf("CONCAT('u', LPAD(1 + (n * 7919) %% %d, 8, '0'))", mod) } // 打散归属
	return []string{
		"SET SESSION cte_max_recursion_depth = 10000000",
		"INSERT INTO users (username, type, student_id, jh_password, wechat_open_id, union_id, lib_password, zf_password, device_id, phone_num, yxy_uid, oauth_password, create_time, theme_preference) " +
			seq(users) + "SELECT " + u + ", 0, " + u + ", SHA2('x',256), CONCAT('open-', n), '', '', '', 'dev', '', CONCAT('uid-', n), '', NOW(3), 'auto' FROM s",
		"UPDATE users SET zf_password = (SELECT c FROM (SELECT zf_password c FROM users WHERE username = '202301010101') x), jh_password = (SELECT c FROM (SELECT jh_password c FROM users WHERE username = '202301010101') y) WHERE username = '" + fmt.Sprintf(benchUserFormat, users/2) + "'",
		"INSERT INTO lessons (username, campus, lesson_name, lesson_place, sections, week, weekday, term, year) " +
			seq(users) + "SELECT " + pick(users) + ", '屏峰', '课程', '教室', '1-2', '1-16', '1', '上', '2025' FROM s",
		"INSERT INTO customize_homes (username, content) " + seq(users) + "SELECT " + u + ", 'a;b;c' FROM s",
		"INSERT INTO theme_permissions (student_id, current_theme_id, current_theme_dark_id, theme_permission) " + seq(users) + "SELECT " + u + ", 1, 2, '{\"theme_id\":[]}' FROM s",
		"INSERT INTO low_battery_alert_subscriptions (user_id, campus, threshold, count) " + seq(users) + "SELECT n + 10, 'zhpf', 20, 1 FROM s",
		"INSERT INTO borrow_records (name, gender, student_id, college, dormitory, contact, campus, supplies_id, count, organization, apply_time, borrow_time, return_time, status) " +
			seq(users/5) + "SELECT '张三', '男', " + pick(users) + ", '学院', '1-1', (SELECT c FROM (SELECT contact c FROM personal_infos LIMIT 1) z), 2, 1 + n % 3, 1, '学生事务大厅', NOW() - INTERVAL n MINUTE, NOW() - INTERVAL n MINUTE, NULL, 3 FROM s",
		"INSERT INTO borrow_records (name, gender, student_id, college, dormitory, contact, campus, supplies_id, count, organization, apply_time, borrow_time, return_time, status) " +
			seq(10) + "SELECT '张三', '男', '" + fmt.Sprintf(benchUserFormat, users/2) + "', '学院', '1-1', (SELECT c FROM (SELECT contact c FROM personal_infos LIMIT 1) z), 2, 1 + n % 3, 1, '学生事务大厅', NOW() - INTERVAL n HOUR, NOW() - INTERVAL n HOUR, NULL, 3 FROM s",
		"INSERT INTO borrow_records (name, gender, student_id, college, dormitory, contact, campus, supplies_id, count, organization, apply_time, borrow_time, return_time, status) " +
			seq(200) + "SELECT '李四', '女', " + pick(users) + ", '学院', '2-1', (SELECT c FROM (SELECT contact c FROM personal_infos LIMIT 1) z), 3, 1 + n % 3, 1, '学生事务大厅', NOW() - INTERVAL n MINUTE, NOW() - INTERVAL n MINUTE, NULL, 4 FROM s",
		"INSERT INTO lost_and_found_records (type, campus, kind, publish_time, is_processed, img1, img2, img3, publisher, item_name, lost_or_found_place, lost_or_found_time, pickup_place, contact, introduction) " +
			seq(5000) + "SELECT n % 2, '屏峰', '证件', NOW() - INTERVAL n MINUTE, n % 10 <> 0, '', '', '', 'Admin', '校园卡', '教室', '上午', '大厅', '', REPEAT('描述', 40) FROM s",
		"INSERT INTO notices (title, publish_time, img1, img2, img3, publisher, content) " + seq(100) + "SELECT CONCAT('通知', n), NOW() - INTERVAL n DAY, '', '', '', 'Admin', REPEAT('正文', 100) FROM s",
		"INSERT INTO announcements (title, content, publish_time) " + seq(10) + "SELECT CONCAT('公告', n), REPEAT('正文', 100), NOW() FROM s",
		"ANALYZE TABLE users, lessons, customize_homes, theme_permissions, borrow_records, lost_and_found_records, low_battery_alert_subscriptions",
	}
} // 生成压测数据

// counters 是服务端计数器快照。
type counters struct{ sql, rows, conns, redis int64 }

// readCounters 读取 MySQL 与 Redis 的服务端计数器。
func readCounters(s *Side) (counters, error) {
	var c counters
	rows, err := s.db.Query("SHOW GLOBAL STATUS WHERE Variable_name IN ('Questions','Com_stmt_prepare','Innodb_rows_read','Connections')")
	if err != nil {
		return c, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return c, err
		}
		n, _ := strconv.ParseInt(v, 10, 64)
		switch k {
		case "Questions", "Com_stmt_prepare":
			c.sql += n
		case "Innodb_rows_read":
			c.rows = n
		case "Connections":
			c.conns = n
		}
	}
	info, err := s.rdb.Info(context.Background(), "stats").Result()
	if err != nil {
		return c, err
	}
	for _, line := range strings.Split(info, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "total_commands_processed:"); ok {
			c.redis, _ = strconv.ParseInt(v, 10, 64)
		}
	}
	return c, rows.Err()
} // 读取服务端计数器

// percentile 返回已排序延迟的分位数（毫秒）。
func percentile(d []time.Duration, p float64) float64 {
	if len(d) == 0 {
		return 0
	}
	i := int(p * float64(len(d)-1))
	return float64(d[i].Microseconds()) / 1000
} // 计算分位数

// runBench 对一侧执行全部接口的测量并写出 out/bench.json。
func runBench(label, bin, configFormat, schemaMode, fixtures, work, out string, opt benchOptions, inf Infra) int {
	fatal := func(err error) int {
		fmt.Fprintln(os.Stderr, "FATAL:", err)
		return 1
	} // 记录致命错误
	absWork, err := filepath.Abs(work)
	if err != nil {
		return fatal(err)
	}
	s := &Side{Name: "bench", Bin: mustAbs(bin), Port: 18083, DBName: "wejh_bench", RedisPort: 16380, StubPort: 19083,
		Work: filepath.Join(absWork, "bench"), ConfigFormat: configFormat, SchemaMode: schemaMode, Migrate: migrateBinPath}
	if err := s.setup(inf); err != nil {
		return fatal(err)
	}
	upstream := 20 // 外部服务的模拟延迟（毫秒）
	stubs := []StubRule{
		{Method: "POST", Path: "/funnel/student/zf/table", DelayMs: upstream, Body: map[string]any{"code": 200, "message": "ok", "data": map[string]any{"lessonsTable": []any{}}}},
		{Method: "POST", Path: "/uc/api/auth", DelayMs: upstream, Body: map[string]any{"code": 200, "msg": "ok", "data": nil}},
		{Method: "GET", Path: "/yxy/api/v1/card/balance", DelayMs: upstream, Body: map[string]any{"code": 0, "data": map[string]any{"balance": "8.80"}}},
		{Method: "POST", Path: "/yxy/api/v1/login/silent", DelayMs: upstream, Body: map[string]any{"code": 0, "data": map[string]any{}}},
		{Method: "GET", Path: "/yxy/api/v1/electricity/surplus", DelayMs: upstream, Body: map[string]any{"code": 0, "data": map[string]any{"display_room_name": "r", "room_str_concat": "R", "surplus": 1.5}}},
	}
	if err := s.start(stubs); err != nil { // 旧版在启动时建表，因此先启动再灌入数据
		return fatal(err)
	}
	defer s.stop()
	for _, name := range []string{"base", "supplies", "themes"} {
		sqlText, err := renderFixture(filepath.Join(fixtures, name+".sql"))
		if err != nil {
			return fatal(err)
		}
		if err := s.execSQL(sqlText); err != nil {
			return fatal(fmt.Errorf("seed %s: %w", name, err))
		}
	}
	conn, err := s.db.Conn(context.Background()) // 会话变量只在同一连接上生效
	if err != nil {
		return fatal(err)
	}
	for _, q := range benchDataSQL(opt.Users) {
		if _, err := conn.ExecContext(context.Background(), q); err != nil {
			return fatal(fmt.Errorf("bench data: %w: %.120s", err, q))
		}
	}
	conn.Close()

	user := fmt.Sprintf(benchUserFormat, opt.Users/2)
	logins := map[string][2]string{"student": {user, "x"}, "stuac": {"stuac", "stuacpass"}, "foru": {"foru", "forupass"}, "admin": {"admin", "adminpass"}}
	actors := map[string]*http.Client{"": {Transport: benchTransport}}
	for name, cred := range logins {
		jar, _ := cookiejar.New(nil)
		c := &http.Client{Jar: jar, Transport: benchTransport, Timeout: 60 * time.Second}
		code, _, err := benchSend(c, s.Port, Request{Method: "POST", Path: "/api/user/login", JSON: map[string]any{"username": cred[0], "password": cred[1]}})
		if err != nil || code != "1" {
			return fatal(fmt.Errorf("login %s: code %s err %v", name, code, err))
		}
		actors[name] = c
	}

	var rows []benchRow
	for _, bc := range benchCases {
		if opt.Filter != "" && !strings.Contains(bc.Name, opt.Filter) {
			continue
		}
		row, err := benchOne(s, bc, actors[bc.Actor], user, opt)
		if err != nil {
			return fatal(fmt.Errorf("%s: %w", bc.Name, err))
		}
		rows = append(rows, row)
		fmt.Printf("%-46s code=%-6s p50=%7.2fms p95=%7.2fms conc_p95=%8.2fms rps=%7.0f sql=%5.1f rows=%9.1f redis=%5.1f up=%4.1f conns=%d failed=%d\n",
			row.Name, row.Code, row.P50ms, row.P95ms, row.ConcP95, row.RPS, row.SQL, row.Rows, row.Redis, row.Upstream, row.NewConns, row.Failed)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return fatal(err)
	}
	b, _ := json.MarshalIndent(map[string]any{"label": label, "users": opt.Users, "sequential": opt.Seq, "concurrency": opt.Conc, "concurrentRequests": opt.ConcTotal, "upstreamDelayMs": upstream, "rows": rows}, "", "  ")
	if err := os.WriteFile(filepath.Join(out, label+".json"), b, 0o644); err != nil {
		return fatal(err)
	}
	return 0
} // 执行一侧的性能测量

// benchTransport 复用足够多的客户端连接，避免压测端的建连开销计入结果。
var benchTransport = &http.Transport{MaxIdleConns: 256, MaxIdleConnsPerHost: 256}

// benchOne 测量一个接口：预热、顺序请求（同时读取计数器）、并发请求。
func benchOne(s *Side, bc benchCase, client *http.Client, user string, opt benchOptions) (benchRow, error) {
	raw, _ := json.Marshal(bc.Req)
	var req Request
	_ = json.Unmarshal([]byte(strings.ReplaceAll(string(raw), "$USER", user)), &req)
	row := benchRow{Name: bc.Name}
	for i := 0; i < 5; i++ {
		code, _, err := benchSend(client, s.Port, req)
		if err != nil {
			return row, err
		}
		row.Code = code
	}
	s.stub.takeCalls()
	before, err := readCounters(s)
	if err != nil {
		return row, err
	}
	lat := make([]time.Duration, 0, opt.Seq)
	began := time.Now()
	done := 0
	for i := 0; i < opt.Seq; i++ {
		code, d, err := benchSend(client, s.Port, req)
		if err != nil || code != row.Code {
			row.Failed++
		}
		lat = append(lat, d)
		done++
		if done >= 10 && time.Since(began) > 3*time.Second { // 慢接口提前结束，保证总时长可控
			break
		}
	}
	time.Sleep(30 * time.Millisecond) // 等待异步的外部调用落入计数
	after, err := readCounters(s)
	if err != nil {
		return row, err
	}
	n := float64(done)
	row.Upstream = float64(len(s.stub.takeCalls())) / n
	row.SQL = float64(after.sql-before.sql-1) / n // 减去读取计数器自身的一条语句
	row.Rows = float64(after.rows-before.rows) / n
	row.Redis = float64(after.redis-before.redis-1) / n
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] }) // 升序排列延迟
	row.P50ms, row.P95ms = percentile(lat, 0.5), percentile(lat, 0.95)

	total := opt.ConcTotal
	if est := time.Duration(row.P50ms*float64(time.Millisecond)) * time.Duration(total) / time.Duration(opt.Conc); est > 3*time.Second {
		total = max(opt.Conc*2, int(3*time.Second/time.Duration(max(row.P50ms, 0.01)*float64(time.Millisecond)))*opt.Conc)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	conc := make([]time.Duration, 0, total)
	jobs := make(chan struct{}, total)
	for i := 0; i < total; i++ {
		jobs <- struct{}{}
	}
	close(jobs)
	began = time.Now()
	for w := 0; w < opt.Conc; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				code, d, err := benchSend(client, s.Port, req)
				mu.Lock()
				if err != nil || code != row.Code {
					row.Failed++
				}
				conc = append(conc, d)
				mu.Unlock()
			}
		}() // 并发工作协程
	}
	wg.Wait()
	row.RPS = float64(total) / time.Since(began).Seconds()
	sort.Slice(conc, func(i, j int) bool { return conc[i] < conc[j] }) // 升序排列延迟
	row.ConcP95 = percentile(conc, 0.95)
	end, err := readCounters(s)
	if err != nil {
		return row, err
	}
	row.NewConns = end.conns - after.conns
	return row, nil
} // 测量单个接口

// benchSend 发送一次请求，返回业务码（非信封响应为 HTTP 状态）与耗时。
func benchSend(c *http.Client, port int, r Request) (string, time.Duration, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d%s", port, r.Path)
	if r.Query != "" {
		url += "?" + r.Query
	}
	var body *strings.Reader
	if r.JSON != nil {
		b, err := json.Marshal(r.JSON)
		if err != nil {
			return "", 0, err
		}
		body = strings.NewReader(string(b))
	} else {
		body = strings.NewReader("")
	}
	req, err := http.NewRequest(r.Method, url, body)
	if err != nil {
		return "", 0, err
	}
	if r.JSON != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	began := time.Now()
	resp, err := c.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	var env struct {
		Code *json.Number `json:"code"`
	}
	err = json.NewDecoder(resp.Body).Decode(&env)
	d := time.Since(began)
	if err != nil || env.Code == nil {
		return fmt.Sprintf("HTTP%d", resp.StatusCode), d, nil
	}
	return env.Code.String(), d, nil
} // 发送请求并计时
