// Package model 领域实体，逐条对应规格条目（注释中标注 ID 便于追溯）。
package model

import "time"

// User 用户（USR-01：账号+显示名+状态；ORG-02：归属组织）
type User struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	OrgID       int64  `json:"orgId"`
	Status      string `json:"status"`
	Roles       []string `json:"roles"`
}

// Org 组织节点（ORG-01 多层树）
type Org struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parentId"`
}

// Ticket 工单（TKT-01 字段 + TKT-02 状态 + TKT-03 优先级 + TKT-09 类型）
type Ticket struct {
	ID          int64     `json:"id"`
	No          string    `json:"no"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	State       string    `json:"state"`
	Priority    string    `json:"priority"`
	Type        string    `json:"type"`
	CreatorID   int64     `json:"creatorId"`
	HandlerID   *int64    `json:"handlerId"`
	OrgID       int64     `json:"orgId"`
	DueAt       *time.Time `json:"dueAt"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// Comment 评论（TKT-06：作者+时点）
type Comment struct {
	ID        int64     `json:"id"`
	TicketID  int64     `json:"ticketId"`
	AuthorID  int64     `json:"authorId"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

// Notification 通知（TKT-08：列表/已读未读/跳转工单）
type Notification struct {
	ID        int64  `json:"id"`
	TicketID  int64  `json:"ticketId"`
	Content   string `json:"content"`
	IsRead    bool   `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
}

// AuditLog 操作审计（AUDIT-01：谁/何时/改了什么）
type AuditLog struct {
	ID        int64     `json:"id"`
	ActorID   int64     `json:"actorId"`
	Action    string    `json:"action"`
	Target    string    `json:"target"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"createdAt"`
}

// 状态常量（TKT-02 四态）
const (
	StatePending  = "pending"  // 待处理
	Stateworking  = "working"  // 处理中
	StateVerifying = "verifying" // 待验证
	StateClosed   = "closed"   // 已关闭
)

// 角色常量（PERM-01）
const (
	RoleSubmitter = "submitter" // 提交人
	RoleHandler   = "handler"   // 处理人
	RoleAdmin     = "admin"     // 管理员
)

// 优先级与 SLA 阈值（TKT-05a：按优先级分级，自然日）
var SLADays = map[string]int{
	"P0": 1,
	"P1": 3,
	"P2": 7,
	"P3": 14,
}

// 合法状态集合（TKT-02：完全可回退——任意态可到任意态）
var ValidStates = map[string]bool{
	StatePending: true, Stateworking: true, StateVerifying: true, StateClosed: true,
}
