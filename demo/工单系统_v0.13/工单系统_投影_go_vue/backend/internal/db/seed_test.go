package db

import (
	"testing"

	"ticket-system/internal/config"
	"ticket-system/internal/testutil"
)

// USR-04：首次启动空库自动建固定管理员 admin/admin123；已有用户不覆盖不重置。
func TestSeedAdminCreatesOnceOnly(t *testing.T) {
	dbPath, err := testutil.DBFile("seed_admin_once")
	if err != nil {
		t.Fatal(err)
	}
	database, err := Open(config.Config{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := Migrate(database); err != nil {
		t.Fatal(err)
	}

	created, err := SeedAdmin(database)
	if err != nil {
		t.Fatalf("首次建管理员失败: %v", err)
	}
	if !created {
		t.Fatal("空库首次应创建管理员")
	}
	var username, role, status string
	var orgID int64
	if err := database.QueryRow(`SELECT username,status,org_id FROM users WHERE username='admin'`).
		Scan(&username, &status, &orgID); err != nil {
		t.Fatalf("未找到 admin: %v", err)
	}
	if status != "enabled" || orgID <= 0 {
		t.Fatalf("admin 状态/组织异常: status=%s org=%d", status, orgID)
	}
	if err := database.QueryRow(`SELECT role FROM user_roles WHERE user_id=(SELECT id FROM users WHERE username='admin')`).
		Scan(&role); err != nil || role != "admin" {
		t.Fatalf("admin 角色异常: role=%s err=%v", role, err)
	}

	// 篡改密码后再次 SeedAdmin，不得覆盖/重置
	_, _ = database.Exec(`UPDATE users SET password_hash='DO_NOT_OVERWRITE' WHERE username='admin'`)
	created2, err := SeedAdmin(database)
	if err != nil {
		t.Fatal(err)
	}
	if created2 {
		t.Fatal("已有用户时不应再次创建")
	}
	var hash string
	_ = database.QueryRow(`SELECT password_hash FROM users WHERE username='admin'`).Scan(&hash)
	if hash != "DO_NOT_OVERWRITE" {
		t.Fatal("已有用户时不应覆盖/重置密码")
	}
}
