// Command gen 从按 deploy/sql 迁移建出的开发库生成 dao/model 与 dao/query（GORM Gen）。
//
//	go run ./cmd/gen -dsn 'root:pass@tcp(127.0.0.1:3306)/wejh_gen_dev'
//
// 只读取显式给出的 DSN，不导入任何在 init() 中读取运行时配置的应用包；只生成白名单中的业务表。
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gorm"
)

// tables 是业务表白名单（与 deploy/sql/migrations 中的表一致；不含 schema_migrations）。
var tables = []string{
	"announcements", "app_lists", "borrow_records", "configs", "customize_homes", "lessons",
	"lost_and_found_records", "lost_kinds", "low_battery_alert_subscriptions", "notices", "personal_infos",
	"qas", "school_bus_search_records", "school_buses", "supplies", "theme_permissions", "themes", "users",
}

// dataTypeMap 按旧模型语义显式映射列类型（Step 5.1 审阅结论）：
//   - tinyint(1) → bool（主题深色、失物类型等布尔列）；tinyint unsigned → uint8（校区）；其余 tinyint → int8。
//   - 时间列在基线中全部为 NULL DEFAULT NULL：映射为 *time.Time，使 NULL 与 nil 一一对应
//     （旧模型用 default:null 标签把零值写成 NULL；非指针 time.Time 在严格模式下会写入零日期失败）。
//   - supplies.deleted_at 保持 gorm.DeletedAt（软删除语义与 Unscoped 可见性）。
var dataTypeMap = map[string]func(gorm.ColumnType) string{
	"tinyint": func(ct gorm.ColumnType) string {
		t, _ := ct.ColumnType()
		switch {
		case strings.HasPrefix(t, "tinyint(1)"):
			return "bool"
		case strings.Contains(t, "unsigned"):
			return "uint8"
		}
		return "int8"
	}, // 映射 tinyint 系列
	"timestamp": nullableTime,
	"datetime":  nullableTime,
}

func nullableTime(ct gorm.ColumnType) string {
	if ct.Name() == "deleted_at" {
		return "gorm.DeletedAt"
	}
	if nullable, ok := ct.Nullable(); ok && nullable {
		return "*time.Time"
	}
	return "time.Time"
} // 映射时间列（可空为指针）

func main() {
	dsn := flag.String("dsn", os.Getenv("WEJH_GEN_DSN"), "开发库 DSN（也可用环境变量 WEJH_GEN_DSN）")
	flag.Parse()
	if *dsn == "" {
		fmt.Fprintln(os.Stderr, "usage: gen -dsn DSN")
		os.Exit(2)
	}
	db, err := gorm.Open(mysql.Open(*dsn), &gorm.Config{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "connect:", err)
		os.Exit(1)
	}
	g := gen.NewGenerator(gen.Config{
		OutPath:           "./dao/query",
		ModelPkgPath:      "./dao/model",
		Mode:              gen.WithDefaultQuery | gen.WithQueryInterface,
		FieldNullable:     false,
		FieldCoverable:    false,
		FieldSignable:     true,
		FieldWithIndexTag: true,
		FieldWithTypeTag:  true,
	})
	g.UseDB(db)
	g.WithDataTypeMap(dataTypeMap)
	var models []any
	for _, t := range tables {
		models = append(models, g.GenerateModel(t))
	}
	g.ApplyBasic(models...)
	g.Execute()
	// 生成函数的中文结尾注释由本命令在生成后确定性地补齐，禁止手工修改生成文件。
	if err := annotateGenerated("dao/model", "dao/query"); err != nil {
		fmt.Fprintln(os.Stderr, "annotate generated code:", err)
		os.Exit(1)
	}
} // 生成模型与类型化查询
