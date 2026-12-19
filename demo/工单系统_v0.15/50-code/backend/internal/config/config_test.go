package config

import (
	"path/filepath"
	"strings"
	"testing"

	"ticket-system/internal/testutil"
)

func envFrom(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// ENV-08：读不到 SPECX_DEMO_DB_PATH 时，默认可执行文件同目录 ticket.db
func TestDefaultDBPath(t *testing.T) {
	cfg := LoadFrom(envFrom(map[string]string{"TICKET_JWT_SECRET": "s"}), `C:\app\bin`)
	want := filepath.Join(`C:\app\bin`, "ticket.db")
	if cfg.DBPath != want {
		t.Errorf("默认路径应为 %s，实际 %s", want, cfg.DBPath)
	}
	if cfg.ListenAddr != ":8080" {
		t.Errorf("监听默认应为 :8080，实际 %s", cfg.ListenAddr)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("仅缺 SPECX_DEMO_DB_PATH 不应报错: %v", err)
	}
}

// ENV-08：生产专用环境变量优先于默认值
func TestProductionEnvOverridesDBPath(t *testing.T) {
	cfg := LoadFrom(envFrom(map[string]string{
		"SPECX_DEMO_DB_PATH": "D:\\data\\my_tickets.db",
		"TICKET_JWT_SECRET":  "s",
		"TICKET_LISTEN_ADDR": ":9090",
	}), `C:\app\bin`)
	if cfg.DBPath != `D:\data\my_tickets.db` {
		t.Errorf("应读取生产环境变量指定的路径，实际 %s", cfg.DBPath)
	}
	if cfg.ListenAddr != ":9090" {
		t.Errorf("监听地址应读取环境变量，实际 %s", cfg.ListenAddr)
	}
}

// ENV-08 防回归：旧变量名不再生效
func TestLegacyDBPathEnvIgnored(t *testing.T) {
	cfg := LoadFrom(envFrom(map[string]string{
		"SPECX_DB_PATH":     `D:\data\legacy.db`,
		"TICKET_JWT_SECRET": "s",
	}), `C:\app\bin`)
	want := filepath.Join(`C:\app\bin`, "ticket.db")
	if cfg.DBPath != want {
		t.Errorf("旧变量 SPECX_DB_PATH 不应生效，期望默认 %s，实际 %s", want, cfg.DBPath)
	}
}

// 非用户确定的 JWT 密钥仍为必需项，缺失即报错
func TestValidateMissingJWTSecret(t *testing.T) {
	cfg := LoadFrom(envFrom(map[string]string{}), `C:\app\bin`)
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "TICKET_JWT_SECRET") {
		t.Errorf("缺少 JWT 密钥应报错，实际: %v", err)
	}
}

// ENV-08：生产环境变量仅生产用，测试库路径不受其影响
func TestTestDBIsolatedFromProductionEnv(t *testing.T) {
	prod := `D:\production\must_not_be_used_in_tests.db`
	t.Setenv(testutil.ProductionEnvVar, prod)
	dbPath, err := testutil.DBFile("config_TestTestDBIsolatedFromProductionEnv")
	if err != nil {
		t.Fatalf("分配测试库失败: %v", err)
	}
	root, err := testutil.RunsRoot()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dbPath, root) {
		t.Errorf("测试库应固定在 %s 下，实际 %s", root, dbPath)
	}
	if strings.Contains(dbPath, "production") {
		t.Errorf("测试库不应受生产环境变量影响: %s", dbPath)
	}
}
