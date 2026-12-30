// Package architecture 用源码检查固定模块之间的依赖方向：
// 兼容适配层 → 应用 API → 仓储端口 / 外部服务端口 ← 仓储实现、外部服务客户端，由 register 组装。
package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const module = "wejh-go/"

var root = filepath.Join("..", "..", "..")

// goFiles 解析目录（含子目录）下的非测试 Go 文件，键为相对仓库根目录的路径。
func goFiles(t *testing.T, dir string) map[string]*ast.File {
	t.Helper()
	files := map[string]*ast.File{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		files[filepath.ToSlash(rel)] = f
		return err
	}) // 遍历并解析源文件
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no Go files under %s", dir)
	}
	return files
} // 解析目录下的源文件

// importsOf 返回文件引用的包路径。
func importsOf(f *ast.File) []string {
	var out []string
	for _, spec := range f.Imports {
		out = append(out, strings.Trim(spec.Path.Value, `"`))
	}
	return out
} // 取引用的包

// TestLayerImports 校验每一层不引用它不应知道的包。
func TestLayerImports(t *testing.T) {
	const (
		gin   = "github.com/gin-gonic/gin"
		gorm  = "gorm.io/"
		redis = "github.com/go-redis/redis"
	)
	rules := []struct {
		dir    string
		forbid []string
	}{
		{"app/application", []string{gin, gorm, redis, "net/http", module + "app/compat", module + "app/repositories", module + "app/infrastructure", module + "app/apiException", module + "dao", module + "config", module + "register"}},
		{"app/repositories", []string{gin, module + "app/compat", module + "app/infrastructure", module + "app/apiException", module + "app/repositories", module + "config", module + "register"}},
		{"app/infrastructure", []string{gin, gorm, module + "app/compat", module + "app/repositories", module + "dao", module + "config", module + "register"}},
		{"app/compat", []string{gorm, redis, module + "app/repositories", module + "app/infrastructure", module + "dao", module + "config", module + "register"}},
		{"app/apiException", []string{gin, gorm, redis, module}},
		{"app/utils", []string{gin, gorm, redis, module}},
		{"config", []string{module + "app", module + "dao", module + "register"}},
	}
	allowed := map[string][]string{ // 逐文件的例外，需要说明理由
		"app/application/imageupload/imageupload.go": {"net/http"}, // 只用 http.DetectContentType 识别图片类型
	}
	for _, rule := range rules {
		for path, f := range goFiles(t, rule.dir) {
			for _, imp := range importsOf(f) {
				for _, bad := range rule.forbid {
					if strings.HasPrefix(imp, bad) && !slices.Contains(allowed[path], imp) {
						t.Errorf("%s must not import %s", path, imp)
					}
				}
			}
		}
	}
} // 校验各层的引用方向

// TestApplicationModulesAreIndependent 校验业务模块互不引用；唯一的公共依赖是用户模块（当前用户与用户类型）。
func TestApplicationModulesAreIndependent(t *testing.T) {
	const prefix = module + "app/application/"
	for path, f := range goFiles(t, "app/application") {
		own := strings.Split(strings.TrimPrefix(path, "app/application/"), "/")[0]
		for _, imp := range importsOf(f) {
			if other, ok := strings.CutPrefix(imp, prefix); ok && other != "user" && other != own {
				t.Errorf("%s: module %s must not depend on module %s", path, own, other)
			}
			if own == "user" && strings.HasPrefix(imp, prefix) {
				t.Errorf("%s: module user must not depend on other modules", path)
			}
		}
	}
} // 校验业务模块相互独立

// TestEachTableHasOneOwner 校验每张表只由一个仓储读写，其他模块经应用 API 访问。
func TestEachTableHasOneOwner(t *testing.T) {
	owners := map[string]map[string]bool{}
	for path, f := range goFiles(t, "app/repositories") {
		repo := strings.Split(path, "/")[2]
		ast.Inspect(f, func(n ast.Node) bool {
			outer, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if inner, ok := outer.X.(*ast.SelectorExpr); ok && inner.Sel.Name == "q" && outer.Sel.Name != "Transaction" {
				if owners[outer.Sel.Name] == nil {
					owners[outer.Sel.Name] = map[string]bool{}
				}
				owners[outer.Sel.Name][repo] = true
			}
			return true
		}) // 收集 r.q.<表> 形式的访问
	}
	if len(owners) < 15 {
		t.Fatalf("only %d tables found; the query field may have been renamed", len(owners))
	}
	for table, repos := range owners {
		if len(repos) != 1 {
			t.Errorf("table %s is used by several repositories: %v", table, repos)
		}
	}
} // 校验表的归属唯一

// TestGinContextStaysInAdapters 校验适配层不把 *gin.Context 传给应用 API：gin 会复用该对象，
// 业务代码只能使用不可变的 c.Request.Context()。
func TestGinContextStaysInAdapters(t *testing.T) {
	checked := 0
	for path, f := range goFiles(t, "app/compat") {
		application := map[string]bool{} // 本文件中引用的应用层包名
		for _, imp := range importsOf(f) {
			if strings.HasPrefix(imp, module+"app/application/") {
				application[imp[strings.LastIndex(imp, "/")+1:]] = true
			}
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			services := map[string]bool{} // 类型来自应用层的参数
			for _, p := range fd.Type.Params.List {
				typ := p.Type
				if star, ok := typ.(*ast.StarExpr); ok {
					typ = star.X
				}
				if sel, ok := typ.(*ast.SelectorExpr); ok {
					if pkg, ok := sel.X.(*ast.Ident); ok && application[pkg.Name] {
						for _, name := range p.Names {
							services[name.Name] = true
						}
					}
				}
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if recv, ok := sel.X.(*ast.Ident); !ok || !services[recv.Name] {
					return true
				}
				checked++
				for _, arg := range call.Args {
					if id, ok := arg.(*ast.Ident); ok && id.Name == "c" {
						t.Errorf("%s: %s passes *gin.Context to the application API", path, fd.Name.Name)
					}
				}
				return true
			}) // 检查对应用 API 的调用
		}
	}
	if checked < 80 {
		t.Fatalf("only %d application calls found", checked)
	}
} // 校验 gin.Context 不进入业务层
