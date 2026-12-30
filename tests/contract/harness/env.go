package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
)

// Side 是参考侧或候选侧的一整套隔离运行环境。
type Side struct {
	Name      string
	Bin       string
	Port      int
	DBName    string
	RedisPort int
	StubPort  int
	Work      string
	// ConfigFormat 为 legacy（./config.yaml，冻结旧版）或 mygo（./conf/config.yaml，Step 3.2b 起的候选）。
	ConfigFormat string
	// SchemaMode 为 automigrate（进程自行建表，冻结旧版）或 sql（启动前用 dbmigrate 建表，
	// 进程使用只有 DML 权限的账号，Step 4.2 起的候选）。
	SchemaMode string
	Migrate    string // dbmigrate 二进制路径（SchemaMode=sql 时使用）
	Instance   int    // 并行运行的实例编号：决定端口、库名、账号与工作目录（0 为默认实例）

	proc    *exec.Cmd
	procErr chan error
	logFile *os.File
	db      *sql.DB
	rdb     *redis.Client
	stub    *Stub
	jars    map[string]*http.Client
	canon   *Canon
}

// Infra 描述共享的容器化 MySQL 连接信息。
type Infra struct {
	MySQLAddr     string
	MySQLPass     string
	SessionDriver string // redis（默认，生产配置）或 memory（旧版 memstore 分支）
	ProbeDuration string // zfCircuit.duration：熔断探活周期（默认 1h，探活场景用短周期）
	Instance      int    // 并行运行的实例编号（见 Side.Instance）
	Shard, Shards int    // 只运行第 Shard 份场景（共 Shards 份；Shards 为 0 时不分片）
}

// mygoConfigTemplate 与 configTemplate 取值一一对应、占位符顺序相同，只是键名换成 mygo 格式（D-008）。
const mygoConfigTemplate = `app:
  name: wejh
  env: test
http_server:
  addr: ":%d"
db:
  database: %s
  host: "127.0.0.1"
  port: %s
  username: root
  password: "%s"
session:
  name: wejh-session
  driver: %s
redis:
  addrs:
    - "127.0.0.1:%d"
  db: 0
biz:
  wechat:
    appid: contract-test-appid
    appsecret: contract-test-secret
  funnel:
    host: "http://127.0.0.1:%d/funnel/"
  zf_circuit:
    student_id: "probe-student"
    oauth_password: "probe-oauth"
    zf_password: "probe-zf"
    duration: %s
    apis:
      - "http://127.0.0.1:%d/funnel/"
  user_center:
    host: "http://127.0.0.1:%d/uc/"
  yxy:
    host: "http://127.0.0.1:%d/yxy/"
log:
  filename: "./logs/app.log"
  max_size: 10
  max_age: 7
  level: 4
`

const configTemplate = `server:
  port: "%d"
database:
  name: %s
  host: "127.0.0.1"
  port: %s
  user: root
  pass: "%s"
session:
  name: wejh-session
  driver: %s
redis:
  host: "127.0.0.1"
  port: %d
  db: 0
  user: root
  pass:
wechat:
  appid: contract-test-appid
  appsecret: contract-test-secret
funnel:
  host: "http://127.0.0.1:%d/funnel/"
zfCircuit:
  studentId: "probe-student"
  oauthPassword: "probe-oauth"
  zfPassword: "probe-zf"
  duration: %s
  apis:
    - "http://127.0.0.1:%d/funnel/"
user:
  host: "http://127.0.0.1:%d/uc/"
yxy:
  host: "http://127.0.0.1:%d/yxy/"
log:
  disableStacktrace: true
  level: "info"
  name: "wjh"
  writer: "file"
  loggerDir: "./logs"
  logMaxSize: 10
  logMaxAge: 7
  logCompress: false
`

// useInstance 把一侧切换到第 n 个并行实例：端口各加 10n，库名、账号与工作目录加后缀，互不共享任何状态。
// 每个实例使用自己的一对 Redis 容器（scripts/contract_env.sh 按 16379+10n、16380+10n 启动）。
func (s *Side) useInstance(n int, absWork string) {
	if n == 0 {
		return
	}
	s.Instance = n
	s.Port += 10 * n
	s.StubPort += 10 * n
	s.RedisPort += 10 * n
	s.DBName = fmt.Sprintf("%s_%d", s.DBName, n)
	s.Work = filepath.Join(absWork, fmt.Sprintf("instance%d", n), s.Name)
} // 切换并行实例

func (s *Side) setup(inf Infra) error {
	if err := s.writeConfig(inf); err != nil {
		return err
	}
	root, err := sql.Open("mysql", fmt.Sprintf("root:%s@tcp(%s)/?parseTime=false&multiStatements=true", inf.MySQLPass, inf.MySQLAddr))
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := root.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS `%s`; CREATE DATABASE `%s` DEFAULT CHARACTER SET utf8mb4", s.DBName, s.DBName)); err != nil {
		return err
	}
	s.db, err = sql.Open("mysql", fmt.Sprintf("root:%s@tcp(%s)/%s?parseTime=false&multiStatements=true&loc=Local", inf.MySQLPass, inf.MySQLAddr, s.DBName))
	if err != nil {
		return err
	}
	s.rdb = redis.NewClient(&redis.Options{Addr: fmt.Sprintf("127.0.0.1:%d", s.RedisPort)})
	if err := s.rdb.FlushAll(context.Background()).Err(); err != nil {
		return fmt.Errorf("redis %d: %w", s.RedisPort, err)
	}
	if s.SchemaMode == "sql" {
		if err := s.prepareSQLSchema(inf); err != nil {
			return err
		}
	}
	s.stub, err = startStub(s.StubPort)
	return err
} // 初始化工作目录、配置、数据库与 Redis

// writeConfig 按本侧的配置格式与建表方式写出配置文件（只写文件，不动数据库）。
func (s *Side) writeConfig(inf Infra) error {
	if err := os.MkdirAll(s.Work, 0o755); err != nil {
		return err
	}
	_, port, _ := net.SplitHostPort(inf.MySQLAddr)
	tmpl, cfgPath := configTemplate, filepath.Join(s.Work, "config.yaml")
	if s.ConfigFormat == "mygo" {
		tmpl, cfgPath = mygoConfigTemplate, filepath.Join(s.Work, "conf", "config.yaml")
	}
	// 清掉另一种格式的旧配置文件，确保进程只能读到本侧声明的格式。
	_ = os.Remove(filepath.Join(s.Work, "config.yaml"))
	_ = os.RemoveAll(filepath.Join(s.Work, "conf"))
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		return err
	}
	cfg := fmt.Sprintf(tmpl, s.Port, s.DBName, port, inf.MySQLPass, inf.SessionDriver, s.RedisPort, s.StubPort, inf.ProbeDuration, s.StubPort, s.StubPort, s.StubPort)
	if s.SchemaMode == "sql" {
		// 运行时账号只有 DML 权限：任何 DDL 都会报错，门禁因此同时证明进程不执行 DDL。
		cfg = strings.Replace(cfg, "username: root\n  password: \""+inf.MySQLPass+"\"", "username: "+dmlUser(s)+"\n  password: \""+dmlPass+"\"", 1)
		if !strings.Contains(cfg, "username: "+dmlUser(s)) {
			return fmt.Errorf("%s: could not switch the config to the DML-only account", s.Name)
		}
	}
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o600); err != nil {
		return err
	}
	return nil
} // 写出本侧配置文件

// attach 让本侧接入已存在的数据库与 Redis（不删库、不清空 Redis），用于回滚演练中先后运行的两个二进制共享同一套数据。
func (s *Side) attach(inf Infra) error {
	if err := s.writeConfig(inf); err != nil {
		return err
	}
	var err error
	s.db, err = sql.Open("mysql", fmt.Sprintf("root:%s@tcp(%s)/%s?parseTime=false&multiStatements=true&loc=Local", inf.MySQLPass, inf.MySQLAddr, s.DBName))
	if err != nil {
		return err
	}
	s.rdb = redis.NewClient(&redis.Options{Addr: fmt.Sprintf("127.0.0.1:%d", s.RedisPort)})
	s.stub, err = startStub(s.StubPort)
	return err
} // 接入已有数据库与 Redis

// dmlPass 是一次性夹具库中 DML 账号的口令。
const dmlPass = "contract-dml"

func dmlUser(s *Side) string {
	if s.Instance > 0 {
		return fmt.Sprintf("wejh_%s%d_dml", s.Name, s.Instance)
	}
	return "wejh_" + s.Name + "_dml"
} // 返回本侧 DML 账号名

func (s *Side) prepareSQLSchema(inf Infra) error {
	out, err := exec.Command(s.Migrate, "-dsn", fmt.Sprintf("root:%s@tcp(%s)/%s", inf.MySQLPass, inf.MySQLAddr, s.DBName), "up").CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: dbmigrate up: %v: %s", s.Name, err, out)
	}
	stmts := []string{
		fmt.Sprintf("DROP USER IF EXISTS '%s'@'%%'", dmlUser(s)),
		fmt.Sprintf("CREATE USER '%s'@'%%' IDENTIFIED BY '%s'", dmlUser(s), dmlPass),
		fmt.Sprintf("GRANT SELECT, INSERT, UPDATE, DELETE ON `%s`.* TO '%s'@'%%'", s.DBName, dmlUser(s)),
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("%s: %s: %w", s.Name, q, err)
		}
	}
	return nil
} // 用 dbmigrate 建表并创建只有 DML 权限的运行账号

func (s *Side) start(baseStub []StubRule) error {
	if err := resetFileRoots(s.Work); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(s.Work, "logs"))
	_ = os.MkdirAll(filepath.Join(s.Work, "logs"), 0o755)
	s.stub.program(baseStub)
	s.stub.takeCalls()
	lf, err := os.OpenFile(filepath.Join(s.Work, "process.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	s.logFile = lf
	cmd := exec.Command(s.Bin)
	cmd.Dir = s.Work
	cmd.Stdout = lf
	cmd.Stderr = lf
	// 所有非本机出站请求都指向一个拒绝连接的代理，保证不会触达真实外部服务。
	cmd.Env = append(os.Environ(), "HTTP_PROXY=http://127.0.0.1:9", "HTTPS_PROXY=http://127.0.0.1:9", "NO_PROXY=127.0.0.1,localhost", "TZ=UTC", "GIN_MODE=release")
	if err := cmd.Start(); err != nil {
		return err
	}
	s.proc = cmd
	s.procErr = make(chan error, 1)
	go func() { s.procErr <- cmd.Wait() }() // 等待进程退出
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-s.procErr:
			s.proc = nil
			return fmt.Errorf("%s exited during startup: %v (see %s)", s.Name, err, lf.Name())
		default:
		}
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", s.Port), 200*time.Millisecond)
		if err == nil {
			c.Close()
			s.jars = map[string]*http.Client{}
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("%s did not listen on %d", s.Name, s.Port)
} // 启动被测进程并等待端口就绪

func (s *Side) stop() (string, error) {
	if s.proc == nil {
		return "not-running", nil
	}
	_ = s.proc.Process.Signal(syscall.SIGTERM)
	var res string
	select {
	case err := <-s.procErr:
		if err != nil {
			res = "exit:" + err.Error()
		} else {
			res = "exit:0"
		}
	case <-time.After(15 * time.Second):
		_ = s.proc.Process.Kill()
		<-s.procErr
		res = "killed-after-15s"
	}
	s.proc = nil
	if s.logFile != nil {
		s.logFile.Close()
	}
	return res, nil
} // 发送 SIGTERM 并记录退出结果

func (s *Side) client(actor string) *http.Client {
	if actor == "" {
		actor = "anon"
	}
	if c, ok := s.jars[actor]; ok {
		return c
	}
	jar, _ := cookiejar.New(nil)
	c := &http.Client{
		Jar:     jar,
		Timeout: 60 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}, // 不跟随重定向
	}
	s.jars[actor] = c
	return c
} // 返回 actor 专属的带 Cookie 客户端

func (s *Side) truncateAll() error {
	tables, err := s.tables()
	if err != nil {
		return err
	}
	for _, t := range tables {
		if _, err := s.db.Exec("TRUNCATE TABLE `" + t + "`"); err != nil {
			return err
		}
	}
	if err := s.rdb.FlushAll(context.Background()).Err(); err != nil {
		return err
	}
	if err := resetFileRoots(s.Work); err != nil {
		return err
	}
	s.jars = map[string]*http.Client{}
	return nil
} // 清空业务表、Redis 与上传目录

// fileRoots 是旧版写入的相对目录：./tmp 为上传暂存，./img 为图片（部署时预先存在，夹具同样预建），
// ./files 为导出的 xlsx（旧版按需创建）。
var fileRoots = []string{"tmp", "img", "files"}

func resetFileRoots(work string) error {
	for _, d := range fileRoots {
		if err := os.RemoveAll(filepath.Join(work, d)); err != nil {
			return err
		}
	}
	return os.MkdirAll(filepath.Join(work, "img"), 0o755)
} // 重建文件夹具目录

func (s *Side) tables() ([]string, error) {
	// 迁移元数据表（候选侧由 dbmigrate 创建）不参与清空与副作用比较。
	rows, err := s.db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name <> 'schema_migrations' ORDER BY table_name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
} // 列出当前库全部表

func (s *Side) execSQL(stmts string) error {
	if strings.TrimSpace(stmts) == "" {
		return nil
	}
	_, err := s.db.Exec(stmts)
	return err
} // 执行夹具 SQL

// queryText 执行只读查询，返回各行（列以 | 连接、NULL 记为 NULL）以换行连接的文本。
func (s *Side) queryText(q string) (string, error) {
	rows, err := s.db.Query(q)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return "", err
	}
	var lines []string
	for rows.Next() {
		vals := make([]sql.NullString, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return "", err
		}
		parts := make([]string, len(cols))
		for i, v := range vals {
			if v.Valid {
				parts[i] = v.String
			} else {
				parts[i] = "NULL"
			}
		}
		lines = append(lines, strings.Join(parts, "|"))
	}
	return strings.Join(lines, "\n"), rows.Err()
} // 在本侧库执行查询并返回文本结果

// sha256Hex 与旧版 CheckLocalLogin 使用的口令摘要一致，仅用于生成夹具。
func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
} // 计算口令摘要

func sortedKeys[M ~map[string]V, V any](m M) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
} // 返回排序后的键

// ctxBG 是夹具操作使用的根上下文。
var ctxBG = context.Background()
