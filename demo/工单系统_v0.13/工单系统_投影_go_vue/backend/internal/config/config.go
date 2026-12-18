// Package config 读取运行配置。
// 规格 ENV-08：数据库连接信息从系统环境变量读取，不使用配置文件。
// 注意：环境变量名由使用者决定，规格未约定；本实现采用的变量名属 P11 AI 补充项（见 docs/投影日志.md）。
package config

import (
	"fmt"
	"os"
)

// Config 运行配置。所有数据库相关字段来自环境变量（ENV-08）。
type Config struct {
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	JWTSecret  string
	ListenAddr string
}

// Load 从系统环境变量加载配置。缺失必需项时返回错误，不静默使用默认值。
func Load() (Config, error) {
	c := Config{
		DBHost:     os.Getenv("TICKET_DB_HOST"),
		DBPort:     os.Getenv("TICKET_DB_PORT"),
		DBName:     os.Getenv("TICKET_DB_NAME"),
		DBUser:     os.Getenv("TICKET_DB_USER"),
		DBPassword: os.Getenv("TICKET_DB_PASSWORD"),
		JWTSecret:  os.Getenv("TICKET_JWT_SECRET"),
		ListenAddr: os.Getenv("TICKET_LISTEN_ADDR"),
	}

	// 端口与监听地址有安全默认值（非连接信息本身）
	if c.DBPort == "" {
		c.DBPort = "3306"
	}
	if c.ListenAddr == "" {
		c.ListenAddr = ":8080"
	}

	// 连接信息必需项缺失即报错，不用默认账号密码静默连库
	missing := []string{}
	if c.DBHost == "" {
		missing = append(missing, "TICKET_DB_HOST")
	}
	if c.DBName == "" {
		missing = append(missing, "TICKET_DB_NAME")
	}
	if c.DBUser == "" {
		missing = append(missing, "TICKET_DB_USER")
	}
	if c.DBPassword == "" {
		missing = append(missing, "TICKET_DB_PASSWORD")
	}
	if c.JWTSecret == "" {
		missing = append(missing, "TICKET_JWT_SECRET")
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("缺少必需环境变量: %v（规格 ENV-08：连接信息从系统环境变量读取）", missing)
	}
	return c, nil
}

// DSN 返回 MySQL 连接串（ENV-04）。
func (c Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}
