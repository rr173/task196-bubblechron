// Package store 提供 SQLite 持久化：建表迁移与各实体的 CRUD。
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Store 包装 SQLite 连接，是所有持久化操作的入口。
type Store struct {
	db *sql.DB
}

// Options 打开数据库的选项。
type Options struct {
	// Path 数据库文件路径；":memory:" 表示内存库（仅测试/自检）。
	Path string
	// WAL 是否启用 WAL 日志模式（文件库默认启用）。
	WAL bool
}

// Open 打开（必要时创建）SQLite 数据库并执行迁移。
func Open(opts Options) (*Store, error) {
	if opts.Path == "" {
		return nil, fmt.Errorf("store: 数据库路径不能为空")
	}
	if opts.Path != ":memory:" {
		if dir := filepath.Dir(opts.Path); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("store: 创建目录失败: %w", err)
			}
		}
	}

	dsn := buildDSN(opts)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("store: 打开数据库失败: %w", err)
	}
	db.SetMaxOpenConns(1) // modernc sqlite 单写者，串行化更安全

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("store: ping 失败: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("store: 迁移失败: %w", err)
	}
	return s, nil
}

// buildDSN 构造 modernc.org/sqlite 的连接串。
func buildDSN(opts Options) string {
	dsn := "file:" + opts.Path
	if opts.Path != ":memory:" {
		dsn += "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	} else {
		dsn += "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	}
	return dsn
}

// Close 关闭底层连接。
func (s *Store) Close() error {
	return s.db.Close()
}

// DB 暴露底层句柄（供事务复用）。
func (s *Store) DB() *sql.DB {
	return s.db
}

// nowUTC 统一的数据库时间戳格式。
func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

// isUniqueViolation 判断错误是否为 SQLite UNIQUE 约束冲突。
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	const msg = "UNIQUE constraint failed"
	return len(err.Error()) >= len(msg) && err.Error()[:len(msg)] == msg
}
