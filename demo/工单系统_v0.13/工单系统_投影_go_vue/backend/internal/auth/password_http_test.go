package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"ticket-system/internal/config"
	"ticket-system/internal/db"
	"ticket-system/internal/model"
	"ticket-system/internal/testutil"
)

// USR-04/05/06 端到端 HTTP 实测：初始 admin 登录 → 本人改密 → 旧密码失效 → 新密码登录
// → 建普通用户 → 管理员重置为临时密码 → 临时密码登录 → 非管理员重置被拒。
func TestPasswordManagementFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dbPath, err := testutil.DBFile("auth_TestPasswordManagementFlow")
	if err != nil {
		t.Fatal(err)
	}
	database, err := db.Open(config.Config{DBPath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := db.Migrate(database); err != nil {
		t.Fatal(err)
	}

	// USR-04 空库自动建 admin
	created, err := db.SeedAdmin(database)
	if err != nil || !created {
		t.Fatalf("SeedAdmin 失败: created=%v err=%v", created, err)
	}
	// 追加一个普通用户用于重置测试
	h0, _ := HashPassword("user1234")
	res, _ := database.Exec(`INSERT INTO users(username,display_name,password_hash,org_id,status,created_at) VALUES(?,?,?,?,?,?)`,
		"wang", "小王", string(h0), 1, "enabled", time.Now())
	uid, _ := res.LastInsertId()
	_, _ = database.Exec(`INSERT INTO user_roles(user_id,role) VALUES(?,?)`, uid, model.RoleSubmitter)

	a := New(database, "test-secret")
	r := gin.New()
	// 注册与本系统一致的路由集（仅认证相关）
	r.POST("/api/login", a.Login)
	secured := r.Group("/api")
	secured.Use(a.Middleware())
	secured.POST("/me/password", a.ChangePassword)
	secured.POST("/users/:id/reset-password", a.ResetPassword)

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
	loginToken := func(user, pass string) string {
		w := do("POST", "/api/login", `{"username":"`+user+`","password":"`+pass+`"}`, "")
		if w.Code != http.StatusOK {
			t.Fatalf("登录 %s 失败: %d %s", user, w.Code, w.Body.String())
		}
		var lr struct {
			Token string `json:"token"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &lr)
		return lr.Token
	}

	adminToken := loginToken("admin", "admin123")

	// USR-05 改密：旧密码错 → 拒绝
	bad := do("POST", "/api/me/password", `{"oldPassword":"wrongpass","newPassword":"newpass1","confirmPassword":"newpass1"}`, adminToken)
	if bad.Code != http.StatusUnauthorized {
		t.Fatalf("旧密码错误应拒绝: %d", bad.Code)
	}
	// 两次不一致 → 拒绝
	bad = do("POST", "/api/me/password", `{"oldPassword":"admin123","newPassword":"newpass1","confirmPassword":"other999"}`, adminToken)
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("确认不一致应拒绝: %d", bad.Code)
	}
	// 新密码 <6 位 → 拒绝
	bad = do("POST", "/api/me/password", `{"oldPassword":"admin123","newPassword":"12345","confirmPassword":"12345"}`, adminToken)
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("新密码过短应拒绝: %d", bad.Code)
	}
	// 正确改密
	ok := do("POST", "/api/me/password", `{"oldPassword":"admin123","newPassword":"newpass1","confirmPassword":"newpass1"}`, adminToken)
	if ok.Code != http.StatusOK {
		t.Fatalf("改密失败: %d %s", ok.Code, ok.Body.String())
	}
	// 旧密码失效 / 新密码可登录
	wOld := do("POST", "/api/login", `{"username":"admin","password":"admin123"}`, "")
	if wOld.Code != http.StatusUnauthorized {
		t.Fatalf("旧密码应失效: %d", wOld.Code)
	}
	adminToken = loginToken("admin", "newpass1")

	// USR-06 重置：管理员重置 wang → 临时密码可登录
	rst := do("POST", "/api/users/"+strconv.FormatInt(uid, 10)+"/reset-password", `{}`, adminToken)
	if rst.Code != http.StatusOK {
		t.Fatalf("管理员重置失败: %d %s", rst.Code, rst.Body.String())
	}
	var rr struct {
		TempPassword string `json:"tempPassword"`
	}
	_ = json.Unmarshal(rst.Body.Bytes(), &rr)
	if rr.TempPassword != TempPassword {
		t.Fatalf("临时密码异常: %s", rr.TempPassword)
	}
	loginToken("wang", TempPassword) // 临时密码可登录

	// 非管理员重置被拒
	userToken := loginToken("wang", TempPassword)
	denied := do("POST", "/api/users/1/reset-password", `{}`, userToken)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("非管理员重置应拒绝: %d", denied.Code)
	}

	// 审计不记明文
	var detail string
	_ = database.QueryRow(`SELECT detail FROM audit_logs WHERE action IN ('change_password','reset_password') ORDER BY id DESC LIMIT 1`).Scan(&detail)
	if bytes.Contains([]byte(detail), []byte("newpass1")) || bytes.Contains([]byte(detail), []byte(TempPassword)) {
		t.Fatalf("审计记录了明文: %s", detail)
	}

	// 落盘保留
	var cnt int
	if err := database.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&cnt); err != nil {
		t.Fatal(err)
	}
	if cnt < 2 {
		t.Fatalf("用户数据未落盘: %d", cnt)
	}
}
