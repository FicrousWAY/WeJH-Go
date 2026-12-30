package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// TableDump 是一张表的列定义与按全部列排序后的行。
type TableDump struct {
	Columns []string    `json:"columns"`
	Types   []string    `json:"types"`
	Rows    [][]*string `json:"rows"`
}

// RedisEntry 是一个 Redis 键的类型、值与剩余毫秒数。
type RedisEntry struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	Value string `json:"value"`
	PTTL  int64  `json:"pttl"`
}

// FileEntry 是上传目录中的一个文件（名称中的 UUID 已规范化）。
type FileEntry struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Snapshot 是一侧在某一时刻的全部可观察副作用。
type Snapshot struct {
	Tables map[string]TableDump `json:"tables"`
	Redis  []RedisEntry         `json:"redis"`
	Files  []FileEntry          `json:"files"`
}

var (
	uuidRe    = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	sessionRe = regexp.MustCompile(`^session_[A-Za-z0-9]+$`)
)

func (s *Side) schema() (map[string]string, error) {
	rows, err := s.db.Query(`SELECT table_name, column_name, ordinal_position, column_type, is_nullable, IFNULL(column_default,'<NULL>'), column_key, extra, IFNULL(collation_name,''), column_comment
		FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name <> 'schema_migrations' ORDER BY table_name, ordinal_position`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var t, c, pos, typ, null, def, key, extra, coll, cmt string
		if err := rows.Scan(&t, &c, &pos, &typ, &null, &def, &key, &extra, &coll, &cmt); err != nil {
			return nil, err
		}
		if key == "MUL" {
			key = "" // 只反映该列有普通索引；索引本身在下面逐个比较
		}
		out[t+"."+c] = strings.Join([]string{pos, typ, null, def, key, extra, coll, cmt}, "|")
	}
	irows, err := s.db.Query(`SELECT table_name, index_name, non_unique, GROUP_CONCAT(CONCAT(column_name, IFNULL(CONCAT('(', sub_part, ')'), ''), IF(collation = 'D', ' DESC', '')) ORDER BY seq_in_index)
		FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name <> 'schema_migrations' GROUP BY table_name, index_name, non_unique`)
	if err != nil {
		return nil, err
	}
	defer irows.Close()
	for irows.Next() {
		var t, i, nu, cols string
		if err := irows.Scan(&t, &i, &nu, &cols); err != nil {
			return nil, err
		}
		out[t+"#index:"+i] = nu + "|" + cols
	}
	return out, irows.Err()
} // 读取业务表结构与索引

func (s *Side) snapshot() (*Snapshot, error) {
	snap := &Snapshot{Tables: map[string]TableDump{}}
	tables, err := s.tables()
	if err != nil {
		return nil, err
	}
	for _, t := range tables {
		d, err := dumpTable(s.db, t)
		if err != nil {
			return nil, err
		}
		snap.Tables[t] = d
	}
	ctx := context.Background()
	keys, err := s.rdb.Keys(ctx, "*").Result()
	if err != nil {
		return nil, err
	}
	for _, k := range keys {
		e := RedisEntry{Key: k}
		e.Type, _ = s.rdb.Type(ctx, k).Result()
		pttl, _ := s.rdb.PTTL(ctx, k).Result()
		e.PTTL = pttl.Milliseconds()
		if pttl < 0 {
			e.PTTL = int64(pttl)
		}
		switch e.Type {
		case "string":
			e.Value, _ = s.rdb.Get(ctx, k).Result()
		case "hash":
			m, _ := s.rdb.HGetAll(ctx, k).Result()
			e.Value = fmt.Sprint(sortedPairs(m))
		case "list":
			l, _ := s.rdb.LRange(ctx, k, 0, -1).Result()
			e.Value = fmt.Sprint(l)
		case "set":
			l, _ := s.rdb.SMembers(ctx, k).Result()
			sort.Strings(l)
			e.Value = fmt.Sprint(l)
		case "zset":
			l, _ := s.rdb.ZRangeWithScores(ctx, k, 0, -1).Result()
			e.Value = fmt.Sprint(l)
		}
		if sessionRe.MatchString(k) {
			e.Key = "session_*"
		}
		snap.Redis = append(snap.Redis, e)
	}
	sort.Slice(snap.Redis, func(i, j int) bool {
		if snap.Redis[i].Key != snap.Redis[j].Key {
			return snap.Redis[i].Key < snap.Redis[j].Key
		}
		if snap.Redis[i].Value != snap.Redis[j].Value {
			return snap.Redis[i].Value < snap.Redis[j].Value
		}
		// 规范化后键和值相同（如同一用户的多个会话）时按剩余时间排序，保证两侧配对稳定。
		return snap.Redis[i].PTTL < snap.Redis[j].PTTL
	}) // 按规范化键、值和剩余时间排序
	for _, dir := range fileRoots {
		root := filepath.Join(s.Work, dir)
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(s.Work, p)
			if d.IsDir() {
				// 目录本身也是副作用（旧版删除空图片字段时会删除空的 ./img 目录）。
				snap.Files = append(snap.Files, FileEntry{Name: uuidRe.ReplaceAllString(rel, "<uuid>") + "/", Size: -1})
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if strings.HasSuffix(p, ".xlsx") {
				// xlsx 只规范化文档属性中的生成时间，其余条目逐字节参与摘要。
				b = []byte(xlsxCanonical(string(b)))
			}
			h := sha256.Sum256(b)
			snap.Files = append(snap.Files, FileEntry{Name: uuidRe.ReplaceAllString(rel, "<uuid>"), Size: int64(len(b)), SHA256: hex.EncodeToString(h[:])})
			return nil
		}) // 收集文件目录内容
	}
	sort.Slice(snap.Files, func(i, j int) bool {
		return snap.Files[i].Name+snap.Files[i].SHA256 < snap.Files[j].Name+snap.Files[j].SHA256
	}) // 按名称与摘要排序
	return snap, nil
} // 采集数据库、Redis 与文件副作用

func dumpTable(db *sql.DB, table string) (TableDump, error) {
	var d TableDump
	crow, err := db.Query(`SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? ORDER BY ordinal_position`, table)
	if err != nil {
		return d, err
	}
	for crow.Next() {
		var c, t string
		if err := crow.Scan(&c, &t); err != nil {
			crow.Close()
			return d, err
		}
		d.Columns = append(d.Columns, c)
		d.Types = append(d.Types, t)
	}
	crow.Close()
	order := make([]string, len(d.Columns))
	for i := range d.Columns {
		order[i] = fmt.Sprint(i + 1)
	}
	rows, err := db.Query("SELECT * FROM `" + table + "` ORDER BY " + strings.Join(order, ","))
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		raw := make([]sql.NullString, len(d.Columns))
		ptrs := make([]any, len(raw))
		for i := range raw {
			ptrs[i] = &raw[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return d, err
		}
		row := make([]*string, len(raw))
		for i, v := range raw {
			if v.Valid {
				s := v.String
				row[i] = &s
			}
		}
		d.Rows = append(d.Rows, row)
	}
	return d, rows.Err()
} // 按全部列排序导出一张表

func sortedPairs(m map[string]string) []string {
	var out []string
	for _, k := range sortedKeys(m) {
		out = append(out, k+"="+m[k])
	}
	return out
} // 将哈希转为有序键值对
