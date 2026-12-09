// Package migrations 嵌入经过审阅的版本化 SQL 迁移文件及其 SHA256 清单。
package migrations

import "embed"

// FS 包含 *.up.sql 与 SHA256SUMS。
//
//go:embed *.sql SHA256SUMS
var FS embed.FS
