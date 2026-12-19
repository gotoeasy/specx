package db

import (
	"os"
	"testing"
	"time"

	"ticket-system/internal/config"
	"ticket-system/internal/testutil"
)

// 实测 SQLite 落盘、建表与关键 SQL 方言（ENV-04 / ENV-08）
// 测试库固定存放、按轮次独立隔离并保留可查。
func TestSQLiteOpenMigrateAndQueries(t *testing.T) {
	dbPath, err := testutil.DBFile("db_TestSQLiteOpenMigrateAndQueries")
	if err != nil {
		t.Fatalf("分配独立测试库失败: %v", err)
	}
	cfg := config.Config{DBPath: dbPath}

	database, err := Open(cfg)
	if err != nil {
		t.Fatalf("打开 SQLite 失败: %v", err)
	}
	defer database.Close()

	if err := Migrate(database); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("数据库文件未落盘: %v", err)
	}

	// 9 张表均存在
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table'`).Scan(&count); err != nil {
		t.Fatalf("查询表清单失败: %v", err)
	}
	if count != 9 {
		t.Errorf("应建 9 张表，实际 %d", count)
	}

	now := time.Now()
	if _, err := database.Exec(`INSERT INTO orgs(name,parent_id,created_at) VALUES(?,?,?)`, "总部", nil, now); err != nil {
		t.Fatalf("插入组织失败: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO users(username,display_name,password_hash,org_id,status,created_at) VALUES(?,?,?,?,?,?)`,
		"admin", "管理员", "hash", 1, "enabled", now); err != nil {
		t.Fatalf("插入用户失败: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO user_roles(user_id,role) VALUES(?,?)`, 1, "admin"); err != nil {
		t.Fatalf("插入角色失败: %v", err)
	}
	due := now.AddDate(0, 0, 1)
	if _, err := database.Exec(`INSERT INTO tickets(no,title,description,state,priority,type,creator_id,org_id,due_at,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`, "TKT-20261219-0001", "测试工单", "desc", "pending", "P0", "general", 1, 1, due, now, now); err != nil {
		t.Fatalf("插入工单失败: %v", err)
	}

	// 统计接口使用的 SQLite 方言
	var trend string
	if err := database.QueryRow(`SELECT strftime('%Y-%m',created_at) FROM tickets`).Scan(&trend); err != nil {
		t.Fatalf("strftime 趋势查询失败: %v", err)
	}
	if trend != now.Format("2006-01") {
		t.Errorf("趋势月份应为 %s，实际 %s", now.Format("2006-01"), trend)
	}
	var orgName string
	if err := database.QueryRow(`SELECT COALESCE(o.name,'未知') FROM tickets t LEFT JOIN orgs o ON t.org_id=o.id`).Scan(&orgName); err != nil {
		t.Fatalf("JOIN 查询失败: %v", err)
	}
	if orgName != "总部" {
		t.Errorf("组织名应为总部，实际 %s", orgName)
	}
	var overdue int
	if err := database.QueryRow(`SELECT COUNT(*) FROM tickets WHERE due_at < ? AND state<>'closed'`, now.AddDate(0, 0, 2)).Scan(&overdue); err != nil {
		t.Fatalf("超时查询失败: %v", err)
	}
	if overdue != 1 {
		t.Errorf("超时应为 1，实际 %d", overdue)
	}

	// 再次 Migrate 幂等
	if err := Migrate(database); err != nil {
		t.Fatalf("重复建表失败: %v", err)
	}

	// 测试库保留可查：写入完成后落盘 .db，且不生成任何辅助文件。
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(dbPath); err != nil || fi.Size() == 0 {
		t.Fatalf("测试库未落盘或为空: err=%v", err)
	}
	if _, err := os.Stat(dbPath + ".meta.json"); !os.IsNotExist(err) {
		t.Fatalf("不应生成 .meta.json: %v", err)
	}
}
