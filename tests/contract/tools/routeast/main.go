// Command routeast 静态解析路由注册（register.Route，旧树为 config/router.Init）与控制器源码，输出路由分组、中间件顺序和请求契约清单。
//
// 用法: go run ./tests/contract/tools/routeast <源码树根目录>
// 运行时路由集合由 routedump 产生，两者在 scripts/route_inventory.sh 中互相核对。
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

type field struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	JSON    string `json:"json,omitempty"`
	Form    string `json:"form,omitempty"`
	Binding string `json:"binding,omitempty"`
}

type binding struct {
	Call   string  `json:"call"`
	Type   string  `json:"type"`
	Fields []field `json:"fields,omitempty"`
}

type contract struct {
	Bindings      []binding `json:"bindings"`
	QueryKeys     []string  `json:"queryKeys"`
	Multipart     bool      `json:"multipart"`
	OtherWrites   []string  `json:"otherWrites"`
	APIExceptions []string  `json:"apiExceptions"`
	Responses     []string  `json:"responses"`
	ServiceCalls  []string  `json:"serviceCalls"`
	SessionCalls  []string  `json:"sessionCalls"`
	File          string    `json:"file"`
}

type route struct {
	Method          string    `json:"method"`
	Path            string    `json:"path"`
	GroupMiddleware []string  `json:"groupMiddleware"`
	RouteMiddleware []string  `json:"routeMiddleware"`
	Handler         string    `json:"handler"`
	Contract        *contract `json:"contract"`
}

type group struct {
	prefix string
	mws    []string
}

type pkgFiles struct {
	files map[string]*ast.File
}

var (
	fset    = token.NewFileSet()
	module  string
	root    string
	pkgs    = map[string]*pkgFiles{}
	methods = map[string]bool{"GET": true, "POST": true, "PUT": true, "DELETE": true, "PATCH": true, "HEAD": true, "OPTIONS": true, "Any": true}
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: routeast <tree-root>")
		os.Exit(2)
	}
	root = os.Args[1]
	modBytes, err := os.ReadFile(filepath.Join(root, "go.mod"))
	must(err)
	module = strings.TrimSpace(strings.TrimPrefix(strings.SplitN(string(modBytes), "\n", 2)[0], "module"))
	must(loadPackages())

	// gbc-template 布局（register.Route）优先；冻结旧版仍是 config/router.Init。
	routerPkg, entry := pkgs[module+"/register"], "Route"
	if routerPkg == nil || findFunc(routerPkg, "Route") == nil {
		routerPkg, entry = pkgs[module+"/config/router"], "Init"
	}
	if routerPkg == nil {
		must(fmt.Errorf("router package not found"))
	}
	var routes []route
	initFn := findFunc(routerPkg, entry)
	interp(routerPkg, initFn.Body.List, map[string]group{}, map[string]string{}, &routes)
	for i := range routes {
		routes[i].Contract = extractContract(routes[i].Handler)
	}
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		return routes[i].Method < routes[j].Method
	}) // 按路径和方法排序
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	must(enc.Encode(routes))
} // 输出静态路由契约清单

// helperRouters 是 register 中只挂载辅助路由的函数：docsRouterInit 只在 app.env 为 dev/test 时挂载 Swagger 文档（D-050），
// 运行时清单工具不加载配置因而不会挂载它，静态清单同样跳过，两者都只含业务路由。
var helperRouters = map[string]bool{"docsRouterInit": true}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
} // 出错即退出

func loadPackages() error {
	return filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && (strings.HasPrefix(name, ".") || name == "tests" || name == "doc") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, filepath.Dir(p))
		ip := module
		if rel != "." {
			ip = module + "/" + filepath.ToSlash(rel)
		}
		if pkgs[ip] == nil {
			pkgs[ip] = &pkgFiles{files: map[string]*ast.File{}}
		}
		pkgs[ip].files[p] = f
		return nil
	}) // 解析非测试 Go 文件
} // 加载源码树全部包

func findFunc(p *pkgFiles, name string) *ast.FuncDecl {
	for _, f := range p.files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == name {
				return fd
			}
		}
	}
	return nil
} // 按名称查找包级函数

func fileOf(p *pkgFiles, n ast.Node) *ast.File {
	for _, f := range p.files {
		if f.Pos() <= n.Pos() && n.End() <= f.End() {
			return f
		}
	}
	return nil
} // 定位节点所在文件

func importPath(f *ast.File, alias string) string {
	for _, im := range f.Imports {
		ip, _ := strconv.Unquote(im.Path.Value)
		name := path.Base(ip)
		if im.Name != nil {
			name = im.Name.Name
		}
		if name == alias {
			return ip
		}
	}
	return ""
} // 解析导入别名对应路径

func exprName(p *pkgFiles, e ast.Expr) string {
	switch x := e.(type) {
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			if ip := importPath(fileOf(p, e), id.Name); ip != "" {
				return ip + "." + x.Sel.Name
			}
			return id.Name + "." + x.Sel.Name
		}
	case *ast.Ident:
		return x.Name
	case *ast.CallExpr:
		// 处理器构造函数（如 legacy.GetAnnouncement(svc)）：以被调用函数作为处理器名称，契约从其函数体（含闭包）提取。
		return exprName(p, x.Fun)
	}
	return fmt.Sprintf("<%T>", e)
} // 表达式转限定名

func strValue(e ast.Expr, consts map[string]string) string {
	switch x := e.(type) {
	case *ast.BasicLit:
		s, _ := strconv.Unquote(x.Value)
		return s
	case *ast.Ident:
		if v, ok := consts[x.Name]; ok {
			return v
		}
	}
	must(fmt.Errorf("unsupported path expression at %s", fset.Position(e.Pos())))
	return ""
} // 求值字符串常量路径

func joinPaths(abs, rel string) string {
	if rel == "" {
		return abs
	}
	final := path.Join(abs, rel)
	if strings.HasSuffix(rel, "/") && !strings.HasSuffix(final, "/") {
		return final + "/"
	}
	return final
} // 复刻 gin 路径拼接规则

func interp(p *pkgFiles, stmts []ast.Stmt, env map[string]group, consts map[string]string, out *[]route) {
	for _, s := range stmts {
		switch st := s.(type) {
		case *ast.DeclStmt:
			if gd, ok := st.Decl.(*ast.GenDecl); ok && gd.Tok == token.CONST {
				for _, sp := range gd.Specs {
					vs := sp.(*ast.ValueSpec)
					for i, n := range vs.Names {
						consts[n.Name] = strValue(vs.Values[i], consts)
					}
				}
			}
		case *ast.BlockStmt:
			interp(p, st.List, env, consts, out)
		case *ast.AssignStmt:
			call, ok := st.Rhs[0].(*ast.CallExpr)
			if !ok {
				continue
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Group" {
				continue
			}
			parent := env[sel.X.(*ast.Ident).Name]
			g := group{prefix: joinPaths(parent.prefix, strValue(call.Args[0], consts))}
			g.mws = append(append([]string{}, parent.mws...), argNames(p, call.Args[1:])...)
			env[st.Lhs[0].(*ast.Ident).Name] = g
		case *ast.ExprStmt:
			call, ok := st.X.(*ast.CallExpr)
			if !ok {
				continue
			}
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				if !methods[fn.Sel.Name] {
					if fn.Sel.Name == "Use" {
						must(fmt.Errorf("unsupported Use at %s", fset.Position(fn.Pos())))
					}
					continue
				}
				g := env[fn.X.(*ast.Ident).Name]
				hs := argNames(p, call.Args[1:])
				*out = append(*out, route{
					Method:          fn.Sel.Name,
					Path:            joinPaths(g.prefix, strValue(call.Args[0], consts)),
					GroupMiddleware: append([]string{}, g.mws...),
					RouteMiddleware: hs[:len(hs)-1],
					Handler:         hs[len(hs)-1],
				})
			case *ast.Ident:
				if helperRouters[fn.Name] {
					continue // 具名辅助路由（不属于旧版业务路由，按环境开关挂载），不计入清单
				}
				fd := findFunc(p, fn.Name)
				if fd == nil {
					continue
				}
				sub := map[string]group{}
				param := fd.Type.Params.List[0].Names[0].Name
				if id, ok := call.Args[0].(*ast.Ident); ok {
					if g, ok := env[id.Name]; ok {
						sub[param] = g
					} else {
						sub[param] = group{}
					}
				}
				interp(p, fd.Body.List, sub, copyMap(consts), out)
			}
		}
	}
} // 解释路由注册语句

func copyMap(m map[string]string) map[string]string {
	c := map[string]string{}
	for k, v := range m {
		c[k] = v
	}
	return c
} // 复制常量表

func argNames(p *pkgFiles, args []ast.Expr) []string {
	var r []string
	for _, a := range args {
		r = append(r, exprName(p, a))
	}
	return r
} // 处理器参数转名称

func extractContract(handler string) *contract {
	i := strings.LastIndex(handler, ".")
	p := pkgs[handler[:i]]
	if p == nil {
		return nil
	}
	fd := findFunc(p, handler[i+1:])
	if fd == nil {
		return nil
	}
	rel, _ := filepath.Rel(root, fset.Position(fd.Pos()).Filename)
	ct := &contract{File: filepath.ToSlash(rel) + ":" + strconv.Itoa(fset.Position(fd.Pos()).Line)}
	seen := map[string]bool{}
	add := func(list *[]string, v string) {
		key := fmt.Sprintf("%p|%s", list, v)
		if !seen[key] {
			seen[key] = true
			*list = append(*list, v)
		}
	} // 去重追加
	visited := map[*ast.FuncDecl]bool{}
	var visit func(fd *ast.FuncDecl, owner string)
	visit = func(fd *ast.FuncDecl, owner string) {
		if visited[fd] {
			return
		}
		visited[fd] = true
		f := fileOf(p, fd)
		params := paramTypes(f, fd)
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok {
					switch id.Name { // 兼容层的公共协议函数（respond.go）：按它们代表的协议动作记录
					case "bindJSON", "bindQuery":
						b := binding{Call: "ShouldB" + id.Name[1:]}
						b.Type, b.Fields = resolveBindType(p, f, fd, x.Args[1])
						ct.Bindings = append(ct.Bindings, b)
						add(&ct.APIExceptions, "ParamError")
						return true
					case "success", "reply":
						add(&ct.Responses, "Envelope")
						if id.Name == "reply" {
							add(&ct.APIExceptions, "ServerError")
						}
						return true
					case "fail", "failErr", "writeError":
						if id.Name == "failErr" {
							add(&ct.APIExceptions, "ServerError")
						}
						return true
					}
					if h := findFunc(p, id.Name); h != nil {
						visit(h, id.Name) // 同包辅助函数（如 termQuery、yxyResult、currentUser）一并解析
					}
					return true
				}
				sel, ok := x.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				recv, _ := sel.X.(*ast.Ident)
				if recv == nil {
					return true
				}
				name := sel.Sel.Name
				ip := importPath(f, recv.Name)
				switch {
				case ip == "" && strings.HasPrefix(name, "ShouldBind"):
					b := binding{Call: name}
					if len(x.Args) == 1 {
						b.Type, b.Fields = resolveBindType(p, f, fd, x.Args[0])
					}
					ct.Bindings = append(ct.Bindings, b)
				case ip == "" && (name == "Query" || name == "DefaultQuery" || name == "GetQuery"):
					if len(x.Args) > 0 {
						if lit, ok := x.Args[0].(*ast.BasicLit); ok {
							s, _ := strconv.Unquote(lit.Value)
							add(&ct.QueryKeys, s)
						}
					}
				case ip == "" && (name == "MultipartForm" || name == "FormFile"):
					ct.Multipart = true
				case ip == "" && (name == "Redirect" || name == "Data" || name == "JSON" || name == "SaveUploadedFile" || name == "SetCookie" || name == "Header"):
					add(&ct.OtherWrites, name)
				case strings.HasSuffix(ip, "/app/utils") && strings.HasPrefix(name, "Json"):
					add(&ct.Responses, name)
				case strings.HasSuffix(ip, "/sessionServices"):
					add(&ct.SessionCalls, name)
				case strings.HasSuffix(ip, "github.com/gin-contrib/sessions"):
					add(&ct.SessionCalls, owner) // 兼容层经 currentUser/setSession 等辅助函数读写会话
				case strings.Contains(ip, "/app/services/") || strings.HasSuffix(ip, "/app/config"):
					add(&ct.ServiceCalls, path.Base(ip)+"."+name)
				case ip == "" && params[recv.Name] != "":
					add(&ct.ServiceCalls, params[recv.Name]+"."+name) // 新应用 API（app/application/...）的方法调用
				}
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok && strings.HasSuffix(importPath(f, id.Name), "/app/apiException") &&
					x.Sel.Name != "AbortWithException" && x.Sel.Name != "AbortWithError" {
					add(&ct.APIExceptions, x.Sel.Name)
				}
			}
			return true
		}) // 遍历函数体
	} // 解析处理器及其同包辅助函数
	visit(fd, fd.Name.Name)
	sort.Strings(ct.APIExceptions)
	sort.Strings(ct.ServiceCalls)
	sort.Strings(ct.SessionCalls)
	sort.Strings(ct.Responses)
	return ct
} // 提取单个处理器的请求契约

// paramTypes 返回函数参数中类型来自 app/application 的参数名到"包.类型"的映射（如 users -> user.Service）。
func paramTypes(f *ast.File, fd *ast.FuncDecl) map[string]string {
	out := map[string]string{}
	for _, fl := range fd.Type.Params.List {
		t := fl.Type
		if st, ok := t.(*ast.StarExpr); ok {
			t = st.X
		}
		sel, ok := t.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || !strings.Contains(importPath(f, pkg.Name), "/app/application/") {
			continue
		}
		for _, nm := range fl.Names {
			out[nm.Name] = pkg.Name + "." + sel.Sel.Name
		}
	}
	return out
} // 提取应用层服务参数

func resolveBindType(p *pkgFiles, f *ast.File, fd *ast.FuncDecl, arg ast.Expr) (string, []field) {
	u, ok := arg.(*ast.UnaryExpr)
	if !ok {
		return "<non-addr>", nil
	}
	id, ok := u.X.(*ast.Ident)
	if !ok {
		return "<expr>", nil
	}
	var typ ast.Expr
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ValueSpec:
			for _, nm := range x.Names {
				if nm.Name == id.Name && x.Type != nil && typ == nil {
					typ = x.Type
				}
			}
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				if li, ok := l.(*ast.Ident); ok && li.Name == id.Name && typ == nil && i < len(x.Rhs) {
					if cl, ok := x.Rhs[i].(*ast.CompositeLit); ok {
						typ = cl.Type
					}
				}
			}
		}
		return true
	}) // 查找绑定变量声明类型
	if typ == nil {
		return "<unknown>", nil
	}
	return describeType(p, f, typ)
} // 解析绑定目标类型

func describeType(p *pkgFiles, f *ast.File, typ ast.Expr) (string, []field) {
	switch t := typ.(type) {
	case *ast.Ident:
		if ts := findType(p, t.Name); ts != nil {
			_, fs := describeType(p, fileOf(p, ts), ts.Type)
			return t.Name, fs
		}
		return t.Name, nil
	case *ast.SelectorExpr:
		ip := importPath(f, t.X.(*ast.Ident).Name)
		if op := pkgs[ip]; op != nil {
			if ts := findType(op, t.Sel.Name); ts != nil {
				_, fs := describeType(op, fileOf(op, ts), ts.Type)
				return path.Base(ip) + "." + t.Sel.Name, fs
			}
		}
		return path.Base(ip) + "." + t.Sel.Name, nil
	case *ast.StructType:
		var fs []field
		for _, fl := range t.Fields.List {
			tag := reflect.StructTag("")
			if fl.Tag != nil {
				s, _ := strconv.Unquote(fl.Tag.Value)
				tag = reflect.StructTag(s)
			}
			names := fl.Names
			if len(names) == 0 {
				names = []*ast.Ident{{Name: typeString(fl.Type)}}
			}
			for _, n := range names {
				fs = append(fs, field{Name: n.Name, Type: typeString(fl.Type), JSON: tag.Get("json"), Form: tag.Get("form"), Binding: tag.Get("binding")})
			}
		}
		return "struct", fs
	case *ast.ArrayType:
		name, fs := describeType(p, f, t.Elt)
		return "[]" + name, fs
	}
	return typeString(typ), nil
} // 描述类型及字段标签

func findType(p *pkgFiles, name string) *ast.TypeSpec {
	for _, f := range p.files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, sp := range gd.Specs {
				if ts := sp.(*ast.TypeSpec); ts.Name.Name == name {
					return ts
				}
			}
		}
	}
	return nil
} // 按名称查找类型声明

func typeString(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return typeString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + typeString(t.X)
	case *ast.ArrayType:
		return "[]" + typeString(t.Elt)
	case *ast.MapType:
		return "map[" + typeString(t.Key) + "]" + typeString(t.Value)
	case *ast.InterfaceType:
		return "interface{}"
	case *ast.StructType:
		return "struct{...}"
	}
	return fmt.Sprintf("%T", e)
} // 类型表达式转字符串
