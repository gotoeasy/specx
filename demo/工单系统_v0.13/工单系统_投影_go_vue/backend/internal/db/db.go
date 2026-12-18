// Package db 数据库连接与初始化。
package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"ticket-system/internal/config"
)

// Open 建立数据库连接（ENV-04 MySQL）。
func Open(cfg config.Config) (*sql.DB, error) {
	database, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	database.SetMaxOpenConns(50) // ENV-03 中小规模·百级并发
	database.SetMaxIdleConns(10)
	database.SetConnMaxLifetime(time.Hour)

	if err := database.Ping(); err != nil {
		return nil, fmt.Errorf("连接数据库失败（请检查环境变量与 MySQL 服务）: %w", err)
	}
	return database, nil
}

// Migrate 执行建表（migrations/001_init.sql 的等价内联，便于单机启动）。
func Migrate(database *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS orgs (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			name VARCHAR(128) NOT NULL,
			parent_id BIGINT NULL,
			created_at DATETIME NOT NULL
		)`, // ORG-01 多层组织树
		`CREATE TABLE IF NOT EXISTS users (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			username VARCHAR(64) NOT NULL UNIQUE,
			display_name VARCHAR(128) NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			org_id BIGINT NOT NULL,
			status VARCHAR(16) NOT NULL DEFAULT 'enabled',
			created_at DATETIME NOT NULL
		)`, // USR-01 / ORG-02 用户归属组织叶子
		`CREATE TABLE IF NOT EXISTS user_roles (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			user_id BIGINT NOT NULL,
			role VARCHAR(32) NOT NULL,
			UNIQUE KEY uk_user_role (user_id, role)
		)`, // PERM-01 RBAC：submitter / handler / admin
		`CREATE TABLE IF NOT EXISTS tickets (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			no VARCHAR(32) NOT NULL UNIQUE,
			title VARCHAR(255) NOT NULL,
			description TEXT,
			state VARCHAR(16) NOT NULL DEFAULT 'pending',
			priority VARCHAR(4) NOT NULL DEFAULT 'P2',
			type VARCHAR(64) NOT NULL DEFAULT 'general',
			creator_id BIGINT NOT NULL,
			handler_id BIGINT NULL,
			org_id BIGINT NOT NULL,
			due_at DATETIME NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`, // TKT-01 / TKT-02 / TKT-03 / TKT-09 / TKT-05a / REL-01
		`CREATE TABLE IF NOT EXISTS comments (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			ticket_id BIGINT NOT NULL,
			author_id BIGINT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME NOT NULL
		)`, // TKT-06
		`CREATE TABLE IF NOT EXISTS attachments (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			ticket_id BIGINT NOT NULL,
			uploader_id BIGINT NOT NULL,
			file_name VARCHAR(255) NOT NULL,
			file_path VARCHAR(512) NOT NULL,
			created_at DATETIME NOT NULL
		)`, // TKT-07
		`CREATE TABLE IF NOT EXISTS notifications (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			user_id BIGINT NOT NULL,
			ticket_id BIGINT NOT NULL,
			content VARCHAR(255) NOT NULL,
			is_read TINYINT NOT NULL DEFAULT 0,
			org_id BIGINT NOT NULL,
			created_at DATETIME NOT NULL
		)`, // TKT-08 轻量通知中心
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			actor_id BIGINT NOT NULL,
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
