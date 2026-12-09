// Command genmeta 校验 dao/model 中生成的列元数据（gorm 标签的 column/type）与数据库业务表结构逐列一致。
//
// 用法: go run ./tests/contract/tools/genmeta -dsn DSN [dao/model]
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := flag.String("dsn", "", "按迁移建出的数据库 DSN")
	flag.Parse()
	dir := "dao/model"
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	gen, err := modelColumns(dir)
	if err != nil {
		fail(err)
	}
	live, err := dbColumns(*dsn)
	if err != nil {
		fail(err)
	}
	var diffs []string
	for _, t := range union(gen, live) {
		g, l := gen[t], live[t]
		if g == nil || l == nil {
			diffs = append(diffs, fmt.Sprintf("table %s generated=%v in database=%v", t, g != nil, l != nil))
			continue
		}
		for _, c := range union(g, l) {
			if g[c] != l[c] {
				diffs = append(diffs, fmt.Sprintf("%s.%s: generated %q, database %q", t, c, g[c], l[c]))
			}
		}
	}
	for _, d := range diffs {
		fmt.Println("DIFF", d)
	}
	cols := 0
	for _, m := range gen {
		cols += len(m)
	}
	fmt.Printf("tables=%d columns=%d diffs=%d\n", len(gen), cols, len(diffs))
	if len(diffs) > 0 {
		os.Exit(1)
	}
} // 比较生成元数据与数据库结构

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
} // 出错退出

// modelColumns 解析生成模型：TableNameXxx 常量给出表名，字段 gorm 标签给出列名与列类型。
func modelColumns(dir string) (map[string]map[string]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]string{}
	for _, f := range files {
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			return nil, err
		}
		table := ""
		cols := map[string]string{}
		ast.Inspect(af, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ValueSpec:
				if len(x.Names) == 1 && strings.HasPrefix(x.Names[0].Name, "TableName") && len(x.Values) == 1 {
					if lit, ok := x.Values[0].(*ast.BasicLit); ok {
						table, _ = strconv.Unquote(lit.Value)
					}
				}
			case *ast.Field:
				if x.Tag == nil {
					return true
				}
				tag, _ := strconv.Unquote(x.Tag.Value)
				var col, typ string
				for _, part := range strings.Split(reflect.StructTag(tag).Get("gorm"), ";") {
					switch {
					case strings.HasPrefix(part, "column:"):
						col = strings.TrimPrefix(part, "column:")
					case strings.HasPrefix(part, "type:"):
						typ = strings.TrimPrefix(part, "type:")
					}
				}
				if col != "" {
					cols[col] = typ
				}
			}
			return true
		}) // 收集表名常量与字段标签
		if table == "" {
			return nil, fmt.Errorf("%s: no TableName constant", f)
		}
		out[table] = cols
	}
	return out, nil
} // 读取生成模型的列元数据

func dbColumns(dsn string) (map[string]map[string]string, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT table_name, column_name, column_type FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name <> 'schema_migrations'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]map[string]string{}
	for rows.Next() {
		var t, c, typ string
		if err := rows.Scan(&t, &c, &typ); err != nil {
			return nil, err
		}
		if out[t] == nil {
			out[t] = map[string]string{}
		}
		out[t][c] = typ
	}
	return out, rows.Err()
} // 读取数据库业务表的列类型

func union[V any](a, b map[string]V) []string {
	m := map[string]bool{}
	for k := range a {
		m[k] = true
	}
	for k := range b {
		m[k] = true
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
} // 合并键并排序
