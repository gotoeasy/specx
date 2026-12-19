// Package config 读取运行配置。
// 规格 ENV-08：生产/运行环境下 SQLite 数据库文件路径由环境变量 SPECX_DEMO_DB_PATH 读取；
// 读不到时默认可执行文件同目录 ticket.db；不使用配置文件。
// 该环境变量仅生产用；测试使用 internal/testutil 提供的按轮次独立隔离库，不读取本变量。
package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// DefaultDBFileName 用户裁决的默认数据库文件名（ENV-08）。
const DefaultDBFileName = "ticket.db"

// DBPathEnvVar 用户裁决的生产专用环境变量名（ENV-08）。
const DBPathEnvVar = "SPECX_DEMO_DB_PATH"

// Config 运行配置。
type Config struct {
	DBPath     string
	JWTSecret  string
	ListenAddr string
}

// Load 从系统环境变量加载生产配置。
func Load() (Config, error) {
	exe, err := os.Executable()
	if err != nil {
		return Config{}, fmt.Errorf("无法确定可执行文件目录: %w", err)
	}
	return LoadFrom(os.Getenv, filepath.Dir(exe)), nil
}

// LoadFrom 供测试注入环境变量读取函数与可执行文件目录。
func LoadFrom(getenv func(string) string, exeDir string) Config {
	dbPath := getenv(DBPathEnvVar)
	if dbPath == "" {
		dbPath = filepath.Join(exeDir, DefaultDBFileName)
	}
	listen := getenv("TICKET_LISTEN_ADDR")
	if listen == "" {
		listen = ":8080"
	}
	return Config{
		DBPath:     dbPath,
		JWTSecret:  getenv("TICKET_JWT_SECRET"),
		ListenAddr: listen,
	}
}

// Validate 校验运行必需项。数据库路径始终有默认兜底，故不因缺少 SPECX_DEMO_DB_PATH 报错。
func (c Config) Validate() error {
	if c.JWTSecret == "" {
		return fmt.Errorf("缺少必需环境变量: TICKET_JWT_SECRET（P11 实现补充：JWT 会话密钥）")
	}
	return nil
}
