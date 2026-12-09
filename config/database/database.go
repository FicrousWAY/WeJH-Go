package database

import (
	"fmt"
	"wejh-go/config/config"

	"github.com/zjutjh/mygo/ndb"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var DB *gorm.DB

// legacyNdbConfig 读取 mygo 格式的 db 配置，并把与旧版不同的 ndb 默认值改回旧行为：
// DSN 仍为 charset=utf8mb4&parseTime=True&loc=Local；日期精度 3（旧版 mysql.Open 的驱动默认值，
// 决定 NowFunc 的时间舍入，与基线中 datetime(3) 列一致；运行时不再 AutoMigrate）；不翻译错误；不建外键；
// 不挂 ndb 日志（gorm 回退到 logger.Default，与旧版相同）；连接池使用 database/sql 默认值。
func legacyNdbConfig() ndb.Config {
	conf := ndb.DefaultConfig
	conf.Charset = "utf8mb4"
	conf.ParseTime = "True"
	conf.Loc = "Local"
	conf.DefaultDatetimePrecision = 3
	conf.TranslateError = false
	conf.DisableForeignKeyConstraintWhenMigrating = true // 关闭外键约束 提升数据库速度
	conf.OpenLogger = false
	conf.MaxIdleConns = 2 // database/sql 默认空闲连接数
	conf.MaxOpenConns = 0
	conf.ConnMaxLifetime = 0
	conf.ConnMaxIdleTime = 0
	// 连接参数来自 mygo 格式的 db 段（host/port/username/password/database 等 ndb 键名）；
	// 上面的兼容默认值仅在配置显式给出同名键时才被覆盖。
	if err := config.Config.UnmarshalKey("db", &conf); err != nil {
		zap.L().Fatal("Database config invalid", zap.Error(err))
	}
	return conf
} // 构造与旧版等价的 ndb 配置

// RequiredSchemaVersion 是本版本代码要求的表结构版本（deploy/sql/migrations 中最新的迁移编号）。
// 应用启动不执行任何 DDL：表结构由 deploy/sql 的 dbmigrate 工具单独维护（Step 4.2，D-011）。
const RequiredSchemaVersion = 1

func Init() { // 初始化数据库
	db, err := ndb.New(legacyNdbConfig())
	if err != nil {
		zap.L().Fatal("Database connect failed", zap.Error(err))
	}
	if err := checkSchemaVersion(db); err != nil {
		zap.L().Fatal("Database schema check failed", zap.Error(err))
	}
	DB = db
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
