// Package db SQLite 数据库连接与初始化。
package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
	"ticket-system/internal/config"
	"ticket-system/internal/model"
)

// Open 打开 SQLite 数据库文件（ENV-04 / ENV-08）。
// 单机运行（ENV-03）：单连接避免文件锁竞争；文件不存在时由 SQLite 自动创建。
func Open(cfg config.Config) (*sql.DB, error) {
	database, err := sql.Open("sqlite3", cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 数据库失败: %w", err)
	}
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)

	if err := database.Ping(); err != nil {
		return nil, fmt.Errorf("打开 SQLite 数据库文件失败（路径: %s）: %w", cfg.DBPath, err)
	}
	return database, nil
}

// Migrate 执行建表（migrations/001_init.sql 的等价内联，便于单机启动）。
func Migrate(database *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS orgs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(128) NOT NULL,
			parent_id INTEGER NULL,
			created_at DATETIME NOT NULL
		)`, // ORG-01 多层组织树
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username VARCHAR(64) NOT NULL UNIQUE,
			display_name VARCHAR(128) NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			org_id INTEGER NOT NULL,
			status VARCHAR(16) NOT NULL DEFAULT 'enabled',
			created_at DATETIME NOT NULL
		)`, // USR-01 / ORG-02 用户归属组织叶子
		`CREATE TABLE IF NOT EXISTS user_roles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			role VARCHAR(32) NOT NULL,
			UNIQUE (user_id, role)
		)`, // PERM-01 RBAC：submitter / handler / admin
		`CREATE TABLE IF NOT EXISTS tickets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			no VARCHAR(32) NOT NULL UNIQUE,
			title VARCHAR(255) NOT NULL,
			description TEXT,
			state VARCHAR(16) NOT NULL DEFAULT 'pending',
			priority VARCHAR(4) NOT NULL DEFAULT 'P2',
			type VARCHAR(64) NOT NULL DEFAULT 'general',
			creator_id INTEGER NOT NULL,
			handler_id INTEGER NULL,
			org_id INTEGER NOT NULL,
			due_at DATETIME NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`, // TKT-01 / TKT-02 / TKT-03 / TKT-09 / TKT-05a / REL-01
		`CREATE TABLE IF NOT EXISTS comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ticket_id INTEGER NOT NULL,
			author_id INTEGER NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME NOT NULL
		)`, // TKT-06
		`CREATE TABLE IF NOT EXISTS attachments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ticket_id INTEGER NOT NULL,
			uploader_id INTEGER NOT NULL,
			file_name VARCHAR(255) NOT NULL,
			file_path VARCHAR(512) NOT NULL,
			created_at DATETIME NOT NULL
		)`, // TKT-07
		`CREATE TABLE IF NOT EXISTS notifications (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			ticket_id INTEGER NOT NULL,
			content VARCHAR(255) NOT NULL,
			is_read TINYINT NOT NULL DEFAULT 0,
			org_id INTEGER NOT NULL,
			created_at DATETIME NOT NULL
		)`, // TKT-08 轻量通知中心
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			actor_id INTEGER NOT NULL,
			action VARCHAR(64) NOT NULL,
			target VARCHAR(128) NOT NULL,
			detail TEXT,
			created_at DATETIME NOT NULL
		)`, // AUDIT-01 谁/何时/改了什么
	}
	for _, stmt := range stmts {
		if _, err := database.Exec(stmt); err != nil {
			return fmt.Errorf("建表失败: %w", err)
		}
	}
	return nil
}

// SeedAdmin 首次启动且数据库无任何用户时创建固定初始管理员（USR-04）。
// 已有用户时不覆盖、不重置任何账号或密码。
// 初始管理员归属组织本规格未约定（P11）：投影实现取"若已有组织则用最小 id，否则建默认组织兜底"，登记为补充项。
func SeedAdmin(database *sql.DB) (created bool, err error) {
	var n int
	if err = database.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return false, err
	}

	tx, err := database.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var orgID int64
	if err = tx.QueryRow(`SELECT id FROM orgs ORDER BY id LIMIT 1`).Scan(&orgID); err == sql.ErrNoRows {
		res, e := tx.Exec(`INSERT INTO orgs(name,parent_id,created_at) VALUES(?,?,?)`, "默认组织", nil, time.Now())
		if e != nil {
			return false, e
		}
		orgID, _ = res.LastInsertId()
	} else if err != nil {
		return false, err
	}

	res, err := tx.Exec(`INSERT INTO users(username,display_name,password_hash,org_id,status,created_at) VALUES(?,?,?,?,?,?)`,
		"admin", "系统管理员", string(hash), orgID, "enabled", time.Now())
	if err != nil {
		return false, err
	}
	uid, _ := res.LastInsertId()
	if _, err = tx.Exec(`INSERT INTO user_roles(user_id,role) VALUES(?,?)`, uid, model.RoleAdmin); err != nil {
		return false, err
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}
