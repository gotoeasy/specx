package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"ticket-system/internal/auth"
	"ticket-system/internal/config"
	"ticket-system/internal/db"
	"ticket-system/internal/model"
	"ticket-system/internal/testutil"
)

// 端到端 HTTP 实测：SQLite 落盘 + 登录 + 建工单 + 流转 + 统计 + 通知 + 审计
// 测试库固定存放、按轮次独立隔离并保留可查。
func TestSQLiteHTTPFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dbPath, err := testutil.DBFile("handler_TestSQLiteHTTPFlow")
	if err != nil {
		t.Fatalf("分配独立测试库失败: %v", err)
	}
	database, err := db.Open(config.Config{DBPath: dbPath})
	if err != nil {
		t.Fatalf("打开 SQLite 失败: %v", err)
	}
	defer database.Close()
	if err := db.Migrate(database); err != nil {
		t.Fatalf("建表失败: %v", err)
	}

	hash, _ := auth.HashPassword("secret123")
	now := time.Now()
	if _, err := database.Exec(`INSERT INTO orgs(name,parent_id,created_at) VALUES(?,?,?)`, "总部", nil, now); err != nil {
		t.Fatal(err)
	}
	res, err := database.Exec(`INSERT INTO users(username,display_name,password_hash,org_id,status,created_at) VALUES(?,?,?,?,?,?)`,
		"admin", "管理员", hash, 1, "enabled", now)
	if err != nil {
		t.Fatal(err)
	}
	uid, _ := res.LastInsertId()
	if _, err := database.Exec(`INSERT INTO user_roles(user_id,role) VALUES(?,?)`, uid, model.RoleAdmin); err != nil {
		t.Fatal(err)
	}

	a := auth.New(database, "test-secret")
	h := New(database, a)
	r := gin.New()
	h.Register(r)

	do := func(method, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	login := do("POST", "/api/login", `{"username":"admin","password":"secret123"}`, "")
	if login.Code != http.StatusOK {
		t.Fatalf("登录失败: %d %s", login.Code, login.Body.String())
	}
	var lr struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(login.Body.Bytes(), &lr)
	if lr.Token == "" {
		t.Fatal("未返回令牌")
	}

	created := do("POST", "/api/tickets", `{"title":"打印机故障","priority":"P0","type":"IT"}`, lr.Token)
	if created.Code != http.StatusCreated {
		t.Fatalf("建工单失败: %d %s", created.Code, created.Body.String())
	}
	var cr struct {
		ID int64  `json:"id"`
		No string `json:"no"`
	}
	_ = json.Unmarshal(created.Body.Bytes(), &cr)
	if cr.ID == 0 || !strings.HasPrefix(cr.No, "TKT-") {
		t.Fatalf("工单编号异常: %+v", cr)
	}

	trans := do("POST", "/api/tickets/1/transition", `{"to":"working"}`, lr.Token)
	if trans.Code != http.StatusOK {
		t.Fatalf("状态流转失败: %d %s", trans.Code, trans.Body.String())
	}

	stats := do("GET", "/api/stats", "", lr.Token)
	if stats.Code != http.StatusOK {
		t.Fatalf("图表统计失败: %d %s", stats.Code, stats.Body.String())
	}
	if !strings.Contains(stats.Body.String(), `"pending":0`) && !strings.Contains(stats.Body.String(), `"working":1`) {
		t.Errorf("统计结果异常: %s", stats.Body.String())
	}

	notifs := do("GET", "/api/notifications", "", lr.Token)
	if notifs.Code != http.StatusOK {
		t.Fatalf("通知中心失败: %d %s", notifs.Code, notifs.Body.String())
	}
	audit := do("GET", "/api/audit", "", lr.Token)
	if audit.Code != http.StatusOK {
		t.Fatalf("审计查询失败: %d %s", audit.Code, audit.Body.String())
	}

	// 测试库落盘并保留可查：仅完成态 .db，无辅助文件。
	if _, err := database.Exec(`SELECT 1`); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(dbPath); err != nil || fi.Size() == 0 {
		t.Fatalf("测试库未落盘或为空: err=%v", err)
	}
	if _, err := os.Stat(dbPath + ".meta.json"); !os.IsNotExist(err) {
		t.Fatalf("不应生成 .meta.json: %v", err)
	}
}
