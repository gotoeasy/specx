package config

import (
	"os"
	"strings"
	"testing"
)

// ENV-08：连接信息缺失必须报错，不静默用默认值
func TestLoadMissingEnv(t *testing.T) {
	for _, k := range []string{"TICKET_DB_HOST", "TICKET_DB_NAME", "TICKET_DB_USER", "TICKET_DB_PASSWORD", "TICKET_JWT_SECRET"} {
		os.Unsetenv(k)
	}
	_, err := Load()
	if err == nil {
		t.Fatal("缺少必需环境变量时应报错")
	}
	if !strings.Contains(err.Error(), "TICKET_DB_HOST") {
		t.Errorf("错误应指出缺失的变量，实际: %v", err)
	}
}

// ENV-08：环境变量提供时正确加载；端口/监听地址有默认值
func TestLoadFromEnv(t *testing.T) {
	os.Setenv("TICKET_DB_HOST", "127.0.0.1")
	os.Setenv("TICKET_DB_NAME", "ticket_system")
	os.Setenv("TICKET_DB_USER", "ticket")
	os.Setenv("TICKET_DB_PASSWORD", "secret")
	os.Setenv("TICKET_JWT_SECRET", "jwtsecret")
	defer func() {
		for _, k := range []string{"TICKET_DB_HOST", "TICKET_DB_NAME", "TICKET_DB_USER", "TICKET_DB_PASSWORD", "TICKET_JWT_SECRET"} {
			os.Unsetenv(k)
		}
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if cfg.DBPort != "3306" {
		t.Errorf("端口默认应为 3306，实际 %s", cfg.DBPort)
	}
	if cfg.ListenAddr != ":8080" {
		t.Errorf("监听默认应为 :8080，实际 %s", cfg.ListenAddr)
	}
	if !strings.Contains(cfg.DSN(), "ticket_system") {
		t.Errorf("DSN 应含库名，实际 %s", cfg.DSN())
	}
}
