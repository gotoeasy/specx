// Package auth 认证与授权（USR-02 密码认证；USR-03 兼容预留；PERM-01 RBAC；GC-01 数据隔离）。
package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"ticket-system/internal/model"
)

// Auth 认证器。USR-03：认证逻辑独立成模块，不写死在业务里，预留扩展位。
type Auth struct {
	db     *sql.DB
	secret []byte
}

func New(database *sql.DB, secret string) *Auth {
	return &Auth{db: database, secret: []byte(secret)}
}

// HashPassword 密码哈希（USR-02）
func HashPassword(plain string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(h), err
}

// Login 密码认证（USR-02），返回 JWT
func (a *Auth) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数不完整"})
		return
	}

	var uid int64
	var hash, status string
	var orgID int64
	err := a.db.QueryRow(`SELECT id,password_hash,status,org_id FROM users WHERE username=?`, req.Username).
		Scan(&uid, &hash, &status, &orgID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
		return
	}
	if status != "enabled" {
		c.JSON(http.StatusForbidden, gin.H{"error": "账号已停用"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
		return
	}

	roles := []string{}
	rows, err := a.db.Query(`SELECT role FROM user_roles WHERE user_id=?`, uid)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var r string
			if rows.Scan(&r) == nil {
				roles = append(roles, r)
			}
		}
	}

	token, err := a.signToken(uid, orgID, roles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签发令牌失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "userId": uid, "roles": roles})
}

func (a *Auth) signToken(uid, orgID int64, roles []string) (string, error) {
	claims := jwt.MapClaims{
		"uid":   uid,
		"org":   orgID,
		"roles": strings.Join(roles, ","),
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.secret)
}

// Principal 当前请求主体
type Principal struct {
	UserID int64
	OrgID  int64
	Roles  []string
}

// Middleware 解析 JWT（USR-02）
func (a *Auth) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			return
		}
		token, err := jwt.Parse(strings.TrimPrefix(h, "Bearer "), func(t *jwt.Token) (interface{}, error) {
			return a.secret, nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "令牌无效"})
			return
		}
		claims := token.Claims.(jwt.MapClaims)
		p := Principal{
			UserID: int64(claims["uid"].(float64)),
			OrgID:  int64(claims["org"].(float64)),
		}
		if r, ok := claims["roles"].(string); ok && r != "" {
			p.Roles = strings.Split(r, ",")
		}
		c.Set("principal", p)
		c.Next()
	}
}

// Current 取当前主体
func Current(c *gin.Context) (Principal, bool) {
	v, ok := c.Get("principal")
	if !ok {
		return Principal{}, false
	}
	return v.(Principal), true
}

// IsAdmin 管理员判定（PERM-01；GC-01 例外：管理员可跨组织）
func IsAdmin(p Principal) bool {
	for _, r := range p.Roles {
		if r == model.RoleAdmin {
			return true
		}
	}
	return false
}

// CanSeeOrg 数据可见性（GC-01：按组织隔离，管理员例外）
func CanSeeOrg(p Principal, orgID int64) bool {
	return IsAdmin(p) || p.OrgID == orgID
}

// RandomToken 生成随机标识（用于工单编号等）
func RandomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// RequireRole 角色守卫（PERM-01）
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := Current(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			return
		}
		for _, r := range p.Roles {
			if r == role || r == model.RoleAdmin {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "权限不足"})
	}
}

// ContextKey 供内部使用
type ContextKey string

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ContextKey("principal"), p)
}
