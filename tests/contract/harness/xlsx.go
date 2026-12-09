package main

import (
	"archive/zip"
	"bytes"
	"io"
	"regexp"
	"sort"
	"strings"
)

// xlsxTimeRe 匹配 docProps/core.xml 中由生成时刻决定的创建/修改时间元素。
var xlsxTimeRe = regexp.MustCompile(`<dcterms:(created|modified)[^>]*>[^<]*</dcterms:(created|modified)>`)

func xlsxEqual(a, b string) bool {
	ea, err1 := zipEntries(a)
	eb, err2 := zipEntries(b)
	if err1 != nil || err2 != nil || len(ea) != len(eb) {
		return false
	}
	for name, va := range ea {
		vb, ok := eb[name]
		if !ok {
			return false
		}
		if name == "docProps/core.xml" {
			va = xlsxTimeRe.ReplaceAllString(va, "<dcterms:$1/>")
			vb = xlsxTimeRe.ReplaceAllString(vb, "<dcterms:$1/>")
		}
		if va != vb {
			return false
		}
	}
	return true
} // 逐条目比较 xlsx 内容（仅规范化文档属性时间）

func zipEntries(s string) (map[string]string, error) {
	r, err := zip.NewReader(bytes.NewReader([]byte(s)), int64(len(s)))
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	names := []string{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		out[f.Name] = string(b)
		names = append(names, f.Name)
	}
	sort.Strings(names)
	return out, nil
} // 读取 zip 全部条目

func xlsxCanonical(s string) string {
	e, err := zipEntries(s)
	if err != nil {
		return s
	}
	var b strings.Builder
	for _, name := range sortedKeys(e) {
		v := e[name]
		if name == "docProps/core.xml" {
			v = xlsxTimeRe.ReplaceAllString(v, "<dcterms:$1/>")
		}
		b.WriteString(name + "\x00" + v + "\x00")
	}
	return b.String()
} // 生成 xlsx 的规范化内容
