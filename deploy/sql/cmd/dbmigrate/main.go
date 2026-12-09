// Command dbmigrate 是发布/开发工具：按 deploy/sql/migrations 中经过审阅的 SQL 管理表结构版本。
// 应用运行时不执行任何 DDL（Step 4.2）；本工具使用具备 DDL 权限的运维账号单独运行。
//
//	cd deploy/sql   # 独立 Go 模块，迁移工具与依赖不进入应用二进制
//	go run ./cmd/dbmigrate -dsn 'user:pass@tcp(host:3306)/db' up       新库：按顺序执行全部迁移
//	go run ./cmd/dbmigrate -dsn ... version                             打印当前版本与 dirty 标记
//	go run ./cmd/dbmigrate -dsn ... check                               比对线上业务表结构与迁移定义
//	go run ./cmd/dbmigrate -dsn ... adopt                               已有库：结构一致才登记为最新版本
//
// 迁移文件在任何操作前都会先按 SHA256SUMS 校验，防止已发布的迁移被改写。
// golang-migrate 的元数据表 schema_migrations 不参与业务表结构比对。
package main

import (
	"bufio"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"

	"wejh-go/deploy/sql/migrations"

	"github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// metadataTable 是 golang-migrate 的版本表，不属于业务表结构。
const metadataTable = "schema_migrations"

func main() {
	dsn := flag.String("dsn", os.Getenv("WEJH_MIGRATE_DSN"), "MySQL DSN（也可用环境变量 WEJH_MIGRATE_DSN）")
	flag.Parse()
	if *dsn == "" || flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: dbmigrate -dsn DSN up|version|check|adopt")
		os.Exit(2)
	}
	if err := run(*dsn, flag.Arg(0)); err != nil {
		fmt.Fprintln(os.Stderr, "dbmigrate:", err)
		os.Exit(1)
	}
} // 解析参数并执行子命令

func run(dsn, cmd string) error {
	if err := verifyChecksums(); err != nil {
		return err
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("invalid DSN: %w", err)
	}
	cfg.MultiStatements = true
	cfg.ParseTime = true
	switch cmd {
	case "up":
		if err := refuseUnversionedExisting(cfg); err != nil {
			return err
		}
		m, err := newMigrate(cfg)
		if err != nil {
			return err
		}
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return err
		}
		return printVersion(m)
	case "version":
		m, err := newMigrate(cfg)
		if err != nil {
			return err
		}
		return printVersion(m)
	case "check":
		diffs, err := compareWithMigrations(cfg)
		if err != nil {
			return err
		}
		return reportDiffs(diffs)
	case "adopt":
		return adopt(cfg)
	}
	return fmt.Errorf("unknown command %q", cmd)
} // 执行子命令

// refuseUnversionedExisting 阻止对已有旧库执行 up：建表语句会在第一张已存在的表上失败并留下 dirty 版本。
func refuseUnversionedExisting(cfg *mysql.Config) error {
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return err
	}
	defer db.Close()
	var versioned, business int
	if err := db.QueryRow(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ? AND table_name = ?`, cfg.DBName, metadataTable).Scan(&versioned); err != nil {
		return err
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ? AND table_name <> ?`, cfg.DBName, metadataTable).Scan(&business); err != nil {
		return err
	}
	if versioned == 0 && business > 0 {
		return fmt.Errorf("database %q already has %d tables but no %s: it is an existing legacy database, use `adopt` instead of `up`", cfg.DBName, business, metadataTable)
	}
	return nil
} // 拒绝对未登记版本的已有库执行 up

func verifyChecksums() error {
	f, err := migrations.FS.Open("SHA256SUMS")
	if err != nil {
		return fmt.Errorf("missing SHA256SUMS: %w", err)
	}
	defer f.Close()
	want := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		parts := strings.Fields(sc.Text())
		if len(parts) == 2 {
			want[parts[1]] = parts[0]
		}
	}
	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		return err
	}
	for _, name := range files {
		b, err := fs.ReadFile(migrations.FS, name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		if want[name] != hex.EncodeToString(sum[:]) {
			return fmt.Errorf("migration %s does not match SHA256SUMS (released migrations must not be edited)", name)
		}
		delete(want, name)
	}
	if len(want) > 0 {
		return fmt.Errorf("SHA256SUMS lists missing migrations: %v", want)
	}
	return nil
} // 按清单校验迁移文件

func newMigrate(cfg *mysql.Config) (*migrate.Migrate, error) {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	driver, err := migratemysql.WithInstance(db, &migratemysql.Config{MigrationsTable: metadataTable})
	if err != nil {
		return nil, err
	}
	return migrate.NewWithInstance("iofs", src, cfg.DBName, driver)
} // 创建 golang-migrate 实例

func printVersion(m *migrate.Migrate) error {
	v, dirty, err := m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		fmt.Println("version=none dirty=false")
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Printf("version=%d dirty=%v\n", v, dirty)
	return nil
} // 打印当前版本

func latestVersion() (uint, error) {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return 0, err
	}
	v, err := src.First()
	if err != nil {
		return 0, err
	}
	for {
		next, err := src.Next(v)
		if err != nil {
			return v, nil
		}
		v = next
	}
} // 取最新迁移版本号

// compareWithMigrations 在临时库中执行全部迁移，再与目标库的业务表结构逐项比较。
func compareWithMigrations(cfg *mysql.Config) ([]string, error) {
	scratch := cfg.Clone()
	scratch.DBName = cfg.DBName + "__wejh_baseline_check"
	admin := cfg.Clone()
	admin.DBName = ""
	adb, err := sql.Open("mysql", admin.FormatDSN())
	if err != nil {
		return nil, err
	}
	defer adb.Close()
	if _, err := adb.Exec("DROP DATABASE IF EXISTS `" + scratch.DBName + "`"); err != nil {
		return nil, err
	}
	if _, err := adb.Exec("CREATE DATABASE `" + scratch.DBName + "` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"); err != nil {
		return nil, err
	}
	defer adb.Exec("DROP DATABASE IF EXISTS `" + scratch.DBName + "`")
	m, err := newMigrate(scratch)
	if err != nil {
		return nil, err
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return nil, fmt.Errorf("apply migrations to scratch database: %w", err)
	}
	want, err := describeSchema(adb, scratch.DBName)
	if err != nil {
		return nil, err
	}
	got, err := describeSchema(adb, cfg.DBName)
	if err != nil {
		return nil, err
	}
	var diffs []string
	keys := map[string]bool{}
	for k := range want {
		keys[k] = true
	}
	for k := range got {
		keys[k] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	for _, k := range sorted {
		if want[k] != got[k] {
			diffs = append(diffs, fmt.Sprintf("%s: expected %q, live %q", k, want[k], got[k]))
		}
	}
	return diffs, nil
} // 比较目标库与迁移定义的业务表结构

// describeSchema 返回业务表的表选项、列定义与索引（排除迁移元数据表）。
func describeSchema(db *sql.DB, schema string) (map[string]string, error) {
	out := map[string]string{}
	queries := []string{
		`SELECT CONCAT(table_name, '#table'), CONCAT_WS('|', engine, table_collation, table_comment)
		 FROM information_schema.tables WHERE table_schema = ? AND table_name <> ?`,
		`SELECT CONCAT(table_name, '.', column_name), CONCAT_WS('|', ordinal_position, column_type, is_nullable,
		        IFNULL(column_default, '<NULL>'), column_key, extra, IFNULL(collation_name, ''), column_comment)
		 FROM information_schema.columns WHERE table_schema = ? AND table_name <> ?`,
		`SELECT CONCAT(table_name, '#index:', index_name), CONCAT_WS('|', non_unique, GROUP_CONCAT(column_name ORDER BY seq_in_index))
		 FROM information_schema.statistics WHERE table_schema = ? AND table_name <> ? GROUP BY table_name, index_name, non_unique`,
	}
	for _, q := range queries {
		rows, err := db.Query(q, schema, metadataTable)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var k, v string
			if err := rows.Scan(&k, &v); err != nil {
				rows.Close()
				return nil, err
			}
			out[k] = v
		}
		rows.Close()
	}
	return out, nil
} // 读取业务表结构描述

func reportDiffs(diffs []string) error {
	if len(diffs) == 0 {
		fmt.Println("schema matches migrations")
		return nil
	}
	for _, d := range diffs {
		fmt.Println("DIFF", d)
	}
	return fmt.Errorf("%d schema differences", len(diffs))
} // 输出结构差异

// adopt 用于已有数据库：只有当前没有版本表且业务表结构与迁移完全一致时，才登记为最新版本（不执行任何建表语句）。
// 比对通过之前不创建 golang-migrate 实例，因为实例初始化会建立版本表；被拒绝的库因此保持原样。
func adopt(cfg *mysql.Config) error {
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return err
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ? AND table_name = ?`, cfg.DBName, metadataTable).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("database already has a migration version table; adopt is only for unversioned legacy databases")
	}
	diffs, err := compareWithMigrations(cfg)
	if err != nil {
		return err
	}
	if err := reportDiffs(diffs); err != nil {
		return fmt.Errorf("refusing to adopt: %w (write a corrective migration or fix the database first)", err)
	}
	v, err := latestVersion()
	if err != nil {
		return err
	}
	m, err := newMigrate(cfg)
	if err != nil {
		return err
	}
	if err := m.Force(int(v)); err != nil {
		return err
	}
	return printVersion(m)
} // 校验后登记已有数据库的基线版本
