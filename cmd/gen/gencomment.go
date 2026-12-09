package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// modelNouns 把生成的模型名映射为中文业务名词，用于拼接生成函数的中文用途注释。
var modelNouns = map[string]string{
	"Announcement": "公告", "AppList": "应用列表", "BorrowRecord": "借用记录", "Config": "系统配置",
	"CustomizeHome": "自定义首页", "Lesson": "自定义课程", "LostAndFoundRecord": "失物招领", "LostKind": "失物类别",
	"LowBatteryAlertSubscription": "低电量订阅", "Notice": "通知", "PersonalInfo": "个人信息", "Qa": "问答",
	"SchoolBus": "校车", "SchoolBusSearchRecord": "校车搜索记录", "Supply": "物资", "Theme": "主题",
	"ThemePermission": "主题权限", "User": "用户",
	// gen.go 中的全局查询入口与事务。
	"Query": "查询入口", "QueryTx": "查询事务", "queryCtx": "查询上下文",
}

// methodPhrases 是生成方法名到中文用途的映射；遇到未登记的名字时生成失败，必须先补充这里（避免写出空泛注释）。
var methodPhrases = map[string]string{
	"Alias": "返回表别名", "As": "设置查询别名", "Assign": "设置查询或初始化时的赋值", "Attrs": "设置初始化属性",
	"Available": "检查连接是否可用", "Begin": "开启事务", "Clauses": "追加 SQL 子句", "Columns": "构造列表达式",
	"Commit": "提交事务", "Create": "插入记录", "CreateInBatches": "分批插入记录", "Debug": "开启调试输出",
	"Delete": "删除记录", "Distinct": "去重查询", "Find": "查询全部匹配记录", "FindByPage": "分页查询并计数",
	"FindInBatch": "分批查询并汇总", "FindInBatches": "分批遍历查询", "First": "按主键升序取首条",
	"FirstOrCreate": "查询不到则创建", "FirstOrInit": "查询不到则初始化", "GetFieldByName": "按名称取字段表达式",
	"Group": "分组", "Having": "分组过滤", "Join": "内连接", "Joins": "关联连接", "Last": "按主键降序取末条",
	"LeftJoin": "左连接", "Limit": "限制条数", "Not": "追加取反条件", "Offset": "设置偏移", "Omit": "忽略字段",
	"Or": "追加或条件", "Order": "设置排序", "Preload": "预加载关联", "ReadDB": "切换到读库",
	"ReplaceDB": "替换全部连接", "Returning": "设置返回字段", "RightJoin": "右连接", "Rollback": "回滚事务",
	"RollbackTo": "回滚到保存点", "Save": "保存记录", "SavePoint": "设置保存点", "Scan": "扫描结果到目标",
	"ScanByPage": "分页扫描并计数", "Scopes": "应用查询作用域", "Select": "选择字段", "Session": "新建会话",
	"Table": "指定表名", "TableName": "返回表名", "Take": "取任意一条", "Transaction": "执行事务",
	"Unscoped": "包含软删除记录", "Where": "追加查询条件", "WithContext": "绑定请求上下文",
	"WriteDB": "切换到写库", "clone": "克隆并绑定连接", "fillFieldMap": "登记字段映射", "replaceDB": "替换底层连接",
	"updateTableName": "按新表名重建字段", "withDO": "绑定底层查询对象",
	"SetDefault": "设置默认全局查询", "Use": "创建查询入口",
}

// closurePhrases 按外层函数名、按闭包在函数内出现的先后顺序给出中文用途；数量不符时生成失败。
var closurePhrases = map[string][]string{
	"FindInBatch": {"逐批调用回调", "汇总每批结果"},
	"Transaction": {"在事务连接上执行回调"},
}

// annotateGenerated 为生成目录中缺少结尾中文注释的函数与闭包补注释并格式化（幂等）。
func annotateGenerated(dirs ...string) error {
	for _, dir := range dirs {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			return err
		}
		sort.Strings(files)
		for _, f := range files {
			if err := annotateFile(f); err != nil {
				return fmt.Errorf("%s: %w", f, err)
			}
		}
	}
	return nil
} // 为生成代码补中文注释

func annotateFile(path string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return err
	}
	commented := map[int]bool{}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			commented[fset.Position(c.Slash).Line] = true
		}
	}
	seen := map[string]int{}    // 外层函数名 → 已登记的闭包数（每个 FuncDecl 单独计数）
	ends := map[int]int{}       // 行号 → 结束于该行的函数体数量
	inserts := map[int]string{} // 行号 → 要追加的注释
	var visit func(n ast.Node, outer string) error
	add := func(body *ast.BlockStmt, text string) error {
		line := fset.Position(body.Rbrace).Line
		ends[line]++
		if commented[line] {
			return nil
		}
		inserts[line] = text
		return nil
	} // 登记一个待补注释的函数体
	visit = func(n ast.Node, outer string) error {
		var err error
		ast.Inspect(n, func(x ast.Node) bool {
			if err != nil {
				return false
			}
			switch fn := x.(type) {
			case *ast.FuncDecl:
				if fn.Body == nil {
					return false
				}
				text, e := declComment(fn)
				if e != nil {
					err = e
					return false
				}
				if err = add(fn.Body, text); err != nil {
					return false
				}
				seen[fn.Name.Name] = 0
				err = visit(fn.Body, fn.Name.Name)
				if err == nil && seen[fn.Name.Name] != len(closurePhrases[fn.Name.Name]) && seen[fn.Name.Name] > 0 {
					err = fmt.Errorf("%s has %d closures but closurePhrases lists %d", fn.Name.Name, seen[fn.Name.Name], len(closurePhrases[fn.Name.Name]))
				}
				return false
			case *ast.FuncLit:
				phrases := closurePhrases[outer]
				i := seen[outer]
				seen[outer]++
				if i >= len(phrases) {
					err = fmt.Errorf("closure #%d inside %q has no entry in closurePhrases", i+1, outer)
					return false
				}
				if err = add(fn.Body, phrases[i]); err != nil {
					return false
				}
				return true
			}
			return true
		}) // 遍历函数与闭包
		return err
	} // 递归登记函数与闭包
	if err := visit(f, ""); err != nil {
		return err
	}
	if len(inserts) == 0 {
		return nil
	}
	lines := strings.Split(string(src), "\n")
	for line, text := range inserts {
		if ends[line] > 1 {
			return fmt.Errorf("line %d ends several function bodies; cannot place one trailing comment per body", line)
		}
		lines[line-1] = strings.TrimRight(lines[line-1], " \t") + " // " + text
	}
	out, err := format.Source([]byte(strings.Join(lines, "\n")))
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
} // 为单个生成文件补注释

// declComment 由接收者（或函数名中的模型名）与方法名拼出中文用途注释。
func declComment(fn *ast.FuncDecl) (string, error) {
	name := fn.Name.Name
	if fn.Recv == nil {
		if strings.HasPrefix(name, "new") {
			model := strings.TrimPrefix(name, "new")
			noun, ok := modelNouns[model]
			if !ok {
				return "", fmt.Errorf("function %s: model %q has no entry in modelNouns", name, model)
			}
			return "创建" + noun + "查询对象", nil
		}
		phrase, ok := methodPhrases[name]
		if !ok {
			return "", fmt.Errorf("function %s has no entry in methodPhrases", name)
		}
		return phrase, nil
	}
	phrase, ok := methodPhrases[name]
	if !ok {
		return "", fmt.Errorf("method %s has no entry in methodPhrases", name)
	}
	noun, err := receiverNoun(fn.Recv.List[0].Type)
	if err != nil {
		return "", fmt.Errorf("method %s: %w", name, err)
	}
	return noun + "：" + phrase, nil
} // 生成函数的中文用途

// receiverNoun 把 *Announcement / announcement / announcementDo 等接收者类型映射为中文名词。
func receiverNoun(e ast.Expr) (string, error) {
	if s, ok := e.(*ast.StarExpr); ok {
		e = s.X
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return "", fmt.Errorf("unsupported receiver %T", e)
	}
	name := id.Name
	if noun, ok := modelNouns[name]; ok {
		return noun, nil
	}
	base := strings.TrimSuffix(name, "Do")
	if base == "" {
		return "", fmt.Errorf("unsupported receiver %q", name)
	}
	model := string(unicode.ToUpper(rune(base[0]))) + base[1:]
	noun, ok := modelNouns[model]
	if !ok {
		return "", fmt.Errorf("receiver %q (model %q) has no entry in modelNouns", name, model)
	}
	if strings.HasSuffix(name, "Do") {
		return noun + "查询", nil
	}
	return noun + "表", nil
} // 接收者类型对应的中文名词
