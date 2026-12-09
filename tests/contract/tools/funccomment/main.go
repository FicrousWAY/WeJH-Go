// Command funccomment 用 Go AST 审计每个函数、方法和闭包的结尾中文用途注释。
//
// 用法: go run ./tests/contract/tools/funccomment [-summary] <文件或目录>...
// 注释必须与函数体右花括号位于同一行、在其之后，且包含至少一个汉字。
// 目录递归扫描时跳过以 . 开头的目录（含冻结参考 .refactor）和 vendor。
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type finding struct {
	pos    token.Position
	kind   string
	name   string
	reason string
}

func main() {
	summary := flag.Bool("summary", false, "只输出统计，不逐条列出缺失项")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: funccomment [-summary] <file-or-dir>...")
		os.Exit(2)
	}
	var files []string
	for _, arg := range flag.Args() {
		files = append(files, collect(arg)...)
	}
	fset := token.NewFileSet()
	total, bad := 0, 0
	for _, f := range files {
		fs, n, err := audit(fset, f)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		total += n
		bad += len(fs)
		if !*summary {
			for _, x := range fs {
				fmt.Printf("%s: %s %s: %s\n", x.pos, x.kind, x.name, x.reason)
			}
		}
	}
	fmt.Printf("files=%d functions=%d missing=%d\n", len(files), total, bad)
	if bad > 0 {
		os.Exit(1)
	}
} // 汇总审计结果并设置退出码

func collect(arg string) []string {
	st, err := os.Stat(arg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if !st.IsDir() {
		return []string{arg}
	}
	var out []string
	_ = filepath.WalkDir(arg, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != arg && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".go") {
			out = append(out, p)
		}
		return nil
	}) // 递归收集 Go 文件
	return out
} // 展开命令行路径

func audit(fset *token.FileSet, file string) ([]finding, int, error) {
	f, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
	if err != nil {
		return nil, 0, err
	}
	// 记录每一行出现的注释（只取起始于该行的注释）。
	byLine := map[int][]*ast.Comment{}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			line := fset.Position(c.Slash).Line
			byLine[line] = append(byLine[line], c)
		}
	}
	// 记录每一行上的函数体右花括号，一条注释只能归属于紧邻的前一个函数体。
	rbraces := map[int][]token.Pos{}
	ast.Inspect(f, func(node ast.Node) bool {
		switch x := node.(type) {
		case *ast.FuncDecl:
			if x.Body != nil {
				rbraces[fset.Position(x.Body.Rbrace).Line] = append(rbraces[fset.Position(x.Body.Rbrace).Line], x.Body.Rbrace)
			}
		case *ast.FuncLit:
			rbraces[fset.Position(x.Body.Rbrace).Line] = append(rbraces[fset.Position(x.Body.Rbrace).Line], x.Body.Rbrace)
		}
		return true
	}) // 收集各行函数体结尾位置
	var out []finding
	n := 0
	check := func(kind, name string, body *ast.BlockStmt) {
		if body == nil {
			return
		}
		n++
		rb := fset.Position(body.Rbrace)
		limit := token.Pos(-1)
		for _, p := range rbraces[rb.Line] {
			if p > body.Rbrace && (limit < 0 || p < limit) {
				limit = p
			}
		}
		var text string
		for _, c := range byLine[rb.Line] {
			if c.Slash > body.Rbrace && (limit < 0 || c.Slash < limit) {
				text = c.Text
				break
			}
		}
		switch {
		case text == "":
			out = append(out, finding{rb, kind, name, "missing trailing comment"})
		case !hasHan(text):
			out = append(out, finding{rb, kind, name, "trailing comment has no Chinese text"})
		}
	} // 检查单个函数体的结尾注释
	ast.Inspect(f, func(node ast.Node) bool {
		switch x := node.(type) {
		case *ast.FuncDecl:
			name := x.Name.Name
			if x.Recv != nil && len(x.Recv.List) > 0 {
				name = recvName(x.Recv.List[0].Type) + "." + name
			}
			check("func", name, x.Body)
		case *ast.FuncLit:
			check("closure", "func literal", x.Body)
		}
		return true
	}) // 遍历函数声明与闭包
	return out, n, nil
} // 审计单个文件

func recvName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return "*" + recvName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return recvName(t.X)
	case *ast.IndexListExpr:
		return recvName(t.X)
	}
	return "?"
} // 取接收者类型名

func hasHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
} // 判断是否包含汉字
