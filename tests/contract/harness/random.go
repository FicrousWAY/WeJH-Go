package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// Canon 把一侧场景内出现的随机令牌（如易校园 device_id）按首次出现顺序替换为 <rand:N>，
// 从而既不比较随机值本身，又能校验同一令牌在后续请求与数据库中的引用关系。
type Canon struct {
	fields map[string]bool
	cols   map[string]bool
	m      map[string]string
}

func newCanon(names []string) *Canon {
	c := &Canon{fields: map[string]bool{}, cols: map[string]bool{}, m: map[string]string{}}
	for _, n := range names {
		if strings.Contains(n, ".") {
			c.cols[n] = true
		} else {
			c.fields[n] = true
		}
	}
	return c
} // 创建随机令牌规范化器

func (c *Canon) token(v string) string {
	if v == "" {
		return v
	}
	if t, ok := c.m[v]; ok {
		return t
	}
	t := fmt.Sprintf("<rand:%d>", len(c.m)+1)
	c.m[v] = t
	return t
} // 返回令牌的规范名

func (c *Canon) values(raw string) string {
	vals, err := url.ParseQuery(raw)
	if err != nil {
		return raw
	}
	changed := false
	for k, vs := range vals {
		if c.fields[k] {
			for i := range vs {
				vs[i] = c.token(vs[i])
			}
			changed = true
		}
	}
	if !changed {
		return raw
	}
	return vals.Encode()
} // 规范化 query/form 中的随机字段

func (c *Canon) jsonBody(raw string) string {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return raw
	}
	changed := false
	var walk func(x any) any
	walk = func(x any) any {
		switch t := x.(type) {
		case map[string]any:
			for _, k := range sortedKeys(t) {
				if s, ok := t[k].(string); ok && c.fields[k] {
					t[k] = c.token(s)
					changed = true
				} else {
					t[k] = walk(t[k])
				}
			}
		case []any:
			for i := range t {
				t[i] = walk(t[i])
			}
		}
		return x
	} // 递归替换随机字段
	v = walk(v)
	if !changed {
		return raw
	}
	b, _ := json.Marshal(v)
	return string(b)
} // 规范化 JSON 体中的随机字段

func (c *Canon) calls(cs []StubCall) {
	if len(c.fields) == 0 {
		return
	}
	for i := range cs {
		cs[i].Query = c.values(cs[i].Query)
		switch {
		case strings.HasPrefix(cs[i].ContentType, "application/x-www-form-urlencoded"):
			cs[i].Body = c.values(cs[i].Body)
		case strings.HasPrefix(cs[i].ContentType, "application/json"):
			cs[i].Body = c.jsonBody(cs[i].Body)
		}
	}
} // 规范化外部调用记录

func (c *Canon) snapshot(s *Snapshot) {
	for _, t := range sortedKeys(s.Tables) {
		d := s.Tables[t]
		for j, col := range d.Columns {
			if !c.cols[t+"."+col] {
				continue
			}
			for _, row := range d.Rows {
				if row[j] != nil {
					v := c.token(*row[j])
					row[j] = &v
				}
			}
		}
	}
} // 规范化快照中的随机列
