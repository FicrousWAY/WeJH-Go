// Package database 通过 mygo ndb 建立数据库连接，并在启动时校验表结构版本。
package database

import (
	"fmt"

	"github.com/zjutjh/mygo/config"
	"github.com/zjutjh/mygo/ndb"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// maxOpenConns 是默认的连接上限：低于 MySQL 默认的 max_connections（151），高并发时在应用内排队，
// 而不是耗尽数据库连接（旧版没有上限，32 个并发导出就会触发 Too many connections）。
const maxOpenConns = 100

// ndbConfig 以 mygo ndb 的默认值为基础，只调整影响旧版行为或每次请求开销的几项；conf/config.yaml 的 db 段可以覆盖。
func ndbConfig() ndb.Config {
	conf := ndb.DefaultConfig
	// 与旧版行为一致的两项：毫秒精度决定写入时间的舍入；不翻译驱动错误。
	conf.DefaultDatetimePrecision = 3
	conf.TranslateError = false

	// 空闲连接数沿用 ndb 默认的 100（旧版为 database/sql 默认的 2，并发稍高就反复新建连接）。
	conf.MaxOpenConns = maxOpenConns
	// 每次写入都是单条语句，自身即原子；不再额外包一层 BEGIN/COMMIT，少两次往返。显式事务不受影响。
	conf.SkipDefaultTransaction = true
	if err := config.Pick().UnmarshalKey("db", &conf); err != nil {
		zap.L().Fatal("Database config invalid", zap.Error(err))
	}
	// interpolateParams 让驱动在客户端拼入（并转义）参数，一条语句一次往返；默认方式要先 PREPARE 再 EXECUTE。
	// ndb 没有附加 DSN 参数的配置项，而 loc 是它拼接 DSN 的最后一项，因此附加在其后。
	conf.Loc += "&interpolateParams=true"
	return conf
} // 构造数据库连接配置

// RequiredSchemaVersion 是本版本代码要求的表结构版本（deploy/sql/migrations 中最新的迁移编号）。
// 应用启动不执行任何 DDL：表结构由 deploy/sql 的 dbmigrate 工具单独维护（Step 4.2，D-011）。
const RequiredSchemaVersion = 2

// New 建立数据库连接；连接失败或表结构版本不符时终止启动。
func New() *gorm.DB {
	db, err := ndb.New(ndbConfig())
	if err != nil {
		zap.L().Fatal("Database connect failed", zap.Error(err))
	}
	if err := checkSchemaVersion(db); err != nil {
		zap.L().Fatal("Database schema check failed", zap.Error(err))
	}
	return db
} // 通过 mygo ndb 建立连接并校验表结构版本

// checkSchemaVersion 只读校验 golang-migrate 的版本表，不做任何结构变更。
func checkSchemaVersion(db *gorm.DB) error {
	var rows []struct {
		Version int64
		Dirty   bool
	}
	err := db.Raw("SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("cannot read schema_migrations (run `dbmigrate up` for a new database or `dbmigrate adopt` for an existing one in deploy/sql): %w", err)
	}
	if len(rows) == 0 {
		return fmt.Errorf("schema_migrations has no version row: the database was never migrated or adopted; run `dbmigrate up` (new) or `dbmigrate adopt` (existing) in deploy/sql")
	}
	row := rows[0]
	if row.Dirty {
		return fmt.Errorf("schema version %d is dirty: a migration failed half-way; repair the database before starting", row.Version)
	}
	if row.Version != RequiredSchemaVersion {
		return fmt.Errorf("schema version %d does not match the version %d required by this build; run deploy/sql dbmigrate", row.Version, RequiredSchemaVersion)
	}
	return nil
} // 校验表结构版本与 dirty 标记
