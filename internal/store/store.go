// Package store 提供 SQLite 持久化层：建表迁移、CRUD 与事务串行化。
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

// Store 封装 SQLite 连接，提供幂等迁移与单写者串行化。
type Store struct {
	db   *sql.DB
	mu   sync.Mutex // SQLite 单写者场景下的写串行化
	path string
}

// Open 打开（或创建）数据库并执行幂等迁移。
// 返回的 Store 可被多个 goroutine 并发使用：读不受锁限制，
// 写通过 mu 串行化以避免 SQLITE_BUSY。
func Open(path string) (*Store, error) {
	if path == "" {
		path = "citeprop.db"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && filepath.Dir(path) != "." {
		return nil, fmt.Errorf("创建数据库目录失败: %w", err)
	}
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	s := &Store{db: db, path: path}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close 关闭底层连接。
func (s *Store) Close() error { return s.db.Close() }

// DB 暴露底层连接供业务包做复杂查询（只读事务请用 WithTx）。
func (s *Store) DB() *sql.DB { return s.db }

// Path 返回数据库文件路径。
func (s *Store) Path() string { return s.path }

// WithTx 在互斥锁保护下执行一个写事务。
func (s *Store) WithTx(fn func(tx *sql.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
