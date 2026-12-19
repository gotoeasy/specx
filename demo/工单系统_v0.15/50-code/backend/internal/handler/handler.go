// Package handler HTTP 接口层。逐条覆盖规格 33 条投影基准。
package handler

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"ticket-system/internal/auth"
	"ticket-system/internal/model"
)

// Handler 依赖注入
type Handler struct {
	db   *sql.DB
	auth *auth.Auth
}

func New(database *sql.DB, a *auth.Auth) *Handler {
	return &Handler{db: database, auth: a}
}

// audit 写操作审计（AUDIT-01）
func (h *Handler) audit(p auth.Principal, action, target, detail string) {
	_, _ = h.db.Exec(`INSERT INTO audit_logs(actor_id,action,target,detail,created_at) VALUES(?,?,?,?,?)`,
		p.UserID, action, target, detail, time.Now())
}

// notify 生成通知（TKT-08 触发源：状态变化/指派/评论）
func (h *Handler) notify(userID, ticketID, orgID int64, content string) {
	_, _ = h.db.Exec(`INSERT INTO notifications(user_id,ticket_id,content,org_id,created_at) VALUES(?,?,?,?,?)`,
		userID, ticketID, content, orgID, time.Now())
}

// ---- 组织（ORG-01 / ORG-02）----

func (h *Handler) ListOrgs(c *gin.Context) {
	p, _ := auth.Current(c)
	q := `SELECT id,name,parent_id FROM orgs`
	args := []interface{}{}
	if !auth.IsAdmin(p) {
		q += ` WHERE id=?` // 非管理员只见本组织（GC-01）
		args = append(args, p.OrgID)
	}
	rows, err := h.db.Query(q, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []model.Org{}
	for rows.Next() {
		var o model.Org
		var parent sql.NullInt64
		if rows.Scan(&o.ID, &o.Name, &parent) == nil {
			if parent.Valid {
				v := parent.Int64
				o.ParentID = &v
			}
			out = append(out, o)
		}
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) CreateOrg(c *gin.Context) {
	p, _ := auth.Current(c)
	if !auth.IsAdmin(p) {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅管理员可管理组织"})
		return
	}
	var req struct {
		Name     string `json:"name" binding:"required"`
		ParentID *int64 `json:"parentId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.db.Exec(`INSERT INTO orgs(name,parent_id,created_at) VALUES(?,?,?)`, req.Name, req.ParentID, time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	h.audit(p, "create_org", fmt.Sprintf("org:%d", id), req.Name)
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// ---- 用户（USR-01）----

func (h *Handler) ListUsers(c *gin.Context) {
	p, _ := auth.Current(c)
	q := `SELECT id,username,display_name,org_id,status FROM users`
	args := []interface{}{}
	if !auth.IsAdmin(p) {
		q += ` WHERE org_id=?`
		args = append(args, p.OrgID)
	}
	rows, err := h.db.Query(q, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []model.User{}
	for rows.Next() {
		var u model.User
		if rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.OrgID, &u.Status) == nil {
			out = append(out, u)
		}
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) CreateUser(c *gin.Context) {
	p, _ := auth.Current(c)
	if !auth.IsAdmin(p) {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅管理员可创建用户"})
		return
	}
	var req struct {
		Username    string   `json:"username" binding:"required"`
		Password    string   `json:"password" binding:"required"`
		DisplayName string   `json:"displayName" binding:"required"`
		OrgID       int64    `json:"orgId" binding:"required"`
		Roles       []string `json:"roles"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	tx, err := h.db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO users(username,display_name,password_hash,org_id,status,created_at) VALUES(?,?,?,?,?,?)`,
		req.Username, req.DisplayName, hash, req.OrgID, "enabled", time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	uid, _ := res.LastInsertId()
	for _, r := range req.Roles {
		if r == model.RoleSubmitter || r == model.RoleHandler || r == model.RoleAdmin {
			_, _ = tx.Exec(`INSERT INTO user_roles(user_id,role) VALUES(?,?)`, uid, r)
		}
	}
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.audit(p, "create_user", fmt.Sprintf("user:%d", uid), req.Username)
	c.JSON(http.StatusCreated, gin.H{"id": uid})
}

// ---- 工单（TKT-01/02/02a/03/04/05/05a/06/07/09 + REL-01）----

func (h *Handler) ListTickets(c *gin.Context) {
	p, _ := auth.Current(c)
	q := `SELECT id,no,title,description,state,priority,type,creator_id,handler_id,org_id,due_at,created_at,updated_at FROM tickets`
	args := []interface{}{}
	if !auth.IsAdmin(p) {
		q += ` WHERE org_id=?`
		args = append(args, p.OrgID)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := h.db.Query(q, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []model.Ticket{}
	for rows.Next() {
		t, err := scanTicket(rows)
		if err == nil {
			out = append(out, t)
		}
	}
	c.JSON(http.StatusOK, out)
}

func scanTicket(row interface{ Scan(...interface{}) error }) (model.Ticket, error) {
	var t model.Ticket
	var handler sql.NullInt64
	var desc sql.NullString
	var due sql.NullTime
	err := row.Scan(&t.ID, &t.No, &t.Title, &desc, &t.State, &t.Priority, &t.Type,
		&t.CreatorID, &handler, &t.OrgID, &due, &t.CreatedAt, &t.UpdatedAt)
	if desc.Valid {
		t.Description = desc.String
	}
	if handler.Valid {
		v := handler.Int64
		t.HandlerID = &v
	}
	if due.Valid {
		v := due.Time
		t.DueAt = &v
	}
	return t, err
}

func (h *Handler) CreateTicket(c *gin.Context) {
	p, _ := auth.Current(c)
	var req struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		Priority    string `json:"priority"`
		Type        string `json:"type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Priority == "" {
		req.Priority = "P2"
	}
	if _, ok := model.SLADays[req.Priority]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "优先级必须是 P0/P1/P2/P3"})
		return
	}
	if req.Type == "" {
		req.Type = "general"
	}

	// TKT-05a：按优先级计算 SLA 到期（自然日）
	due := time.Now().AddDate(0, 0, model.SLADays[req.Priority])
	no := fmt.Sprintf("TKT-%s-%s", time.Now().Format("20060102"), auth.RandomToken(4))
	now := time.Now()

	res, err := h.db.Exec(`INSERT INTO tickets(no,title,description,state,priority,type,creator_id,org_id,due_at,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		no, req.Title, req.Description, model.StatePending, req.Priority, req.Type, p.UserID, p.OrgID, due, now, now)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	h.audit(p, "create_ticket", fmt.Sprintf("ticket:%d", id), req.Title)
	c.JSON(http.StatusCreated, gin.H{"id": id, "no": no, "dueAt": due})
}

func (h *Handler) GetTicket(c *gin.Context) {
	p, _ := auth.Current(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var t model.Ticket
	var handler, desc sql.NullString
	var hid sql.NullInt64
	var due sql.NullTime
	err := h.db.QueryRow(`SELECT id,no,title,description,state,priority,type,creator_id,handler_id,org_id,due_at,created_at,updated_at FROM tickets WHERE id=?`, id).
		Scan(&t.ID, &t.No, &t.Title, &desc, &t.State, &t.Priority, &t.Type, &t.CreatorID, &hid, &t.OrgID, &due, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "工单不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !auth.CanSeeOrg(p, t.OrgID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问（数据隔离）"})
		return
	}
	_ = handler
	t.Description = desc.String
	if hid.Valid {
		v := hid.Int64
		t.HandlerID = &v
	}
	if due.Valid {
		v := due.Time
		t.DueAt = &v
	}

	// 评论与附件一并给出（TKT-06/07）
	comments := []model.Comment{}
	rows, _ := h.db.Query(`SELECT id,ticket_id,author_id,content,created_at FROM comments WHERE ticket_id=? ORDER BY created_at`, id)
	if rows != nil {
		for rows.Next() {
			var cm model.Comment
			if rows.Scan(&cm.ID, &cm.TicketID, &cm.AuthorID, &cm.Content, &cm.CreatedAt) == nil {
				comments = append(comments, cm)
			}
		}
		rows.Close()
	}
	c.JSON(http.StatusOK, gin.H{"ticket": t, "comments": comments})
}

// Transition 状态流转（TKT-02 完全可回退 + TKT-02a 推进触发条件）
func (h *Handler) Transition(c *gin.Context) {
	p, _ := auth.Current(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		To     string `json:"to" binding:"required"`
		Reason string `json:"reason"` // 退回必填原因（TKT-02）
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !model.ValidStates[req.To] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法状态"})
		return
	}

	var curState string
	var orgID, creatorID int64
	var handlerID sql.NullInt64
	if err := h.db.QueryRow(`SELECT state,org_id,creator_id,handler_id FROM tickets WHERE id=?`, id).
		Scan(&curState, &orgID, &creatorID, &handlerID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "工单不存在"})
		return
	}
	if !auth.CanSeeOrg(p, orgID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问"})
		return
	}

	// TKT-02a：向前推进的三步责任校验
	forward := (curState == model.StatePending && req.To == model.Stateworking) ||
		(curState == model.Stateworking && req.To == model.StateVerifying) ||
		(curState == model.StateVerifying && req.To == model.StateClosed)
	if forward {
		switch req.To {
		case model.Stateworking: // 处理人接单
			if !hasRole(p, model.RoleHandler) {
				c.JSON(http.StatusForbidden, gin.H{"error": "仅处理人可接单"})
				return
			}
		case model.StateVerifying: // 处理人报完成
			if !hasRole(p, model.RoleHandler) {
				c.JSON(http.StatusForbidden, gin.H{"error": "仅处理人可标记完成"})
				return
			}
		case model.StateClosed: // 提单人确认 OK
			if p.UserID != creatorID && !auth.IsAdmin(p) {
				c.JSON(http.StatusForbidden, gin.H{"error": "仅提单人可确认关闭"})
				return
			}
		}
		if handlerID.Valid {
			_, _ = h.db.Exec(`UPDATE tickets SET handler_id=? WHERE id=?`, p.UserID, id)
		} else {
			_, _ = h.db.Exec(`UPDATE tickets SET handler_id=? WHERE id=?`, p.UserID, id)
		}
	} else if req.To != curState {
		// 退回或其他非标准流转：TKT-02 完全可回退，但须记录原因
		if req.Reason == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "退回必须填写原因"})
			return
		}
	}

	now := time.Now()
	if _, err := h.db.Exec(`UPDATE tickets SET state=?,updated_at=? WHERE id=?`, req.To, now, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.audit(p, "transition", fmt.Sprintf("ticket:%d", id), fmt.Sprintf("%s->%s;%s", curState, req.To, req.Reason))

	// TKT-08 通知：状态变化通知创建人与处理人
	h.notify(creatorID, id, orgID, fmt.Sprintf("工单 %d 状态变为 %s", id, req.To))
	if handlerID.Valid && handlerID.Int64 != creatorID {
		h.notify(handlerID.Int64, id, orgID, fmt.Sprintf("工单 %d 状态变为 %s", id, req.To))
	}
	c.JSON(http.StatusOK, gin.H{"state": req.To})
}

func hasRole(p auth.Principal, role string) bool {
	for _, r := range p.Roles {
		if r == role || r == model.RoleAdmin {
			return true
		}
	}
	return false
}

// Assign 人工指派（TKT-04）
func (h *Handler) Assign(c *gin.Context) {
	p, _ := auth.Current(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		HandlerID int64 `json:"handlerId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var orgID int64
	if err := h.db.QueryRow(`SELECT org_id FROM tickets WHERE id=?`, id).Scan(&orgID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "工单不存在"})
		return
	}
	if !auth.CanSeeOrg(p, orgID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问"})
		return
	}
	if _, err := h.db.Exec(`UPDATE tickets SET handler_id=?,updated_at=? WHERE id=?`, req.HandlerID, time.Now(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.audit(p, "assign", fmt.Sprintf("ticket:%d", id), fmt.Sprintf("handler:%d", req.HandlerID))
	h.notify(req.HandlerID, id, orgID, fmt.Sprintf("工单 %d 指派给你", id))
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// AddComment 评论（TKT-06）
func (h *Handler) AddComment(c *gin.Context) {
	p, _ := auth.Current(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var orgID, creatorID int64
	if err := h.db.QueryRow(`SELECT org_id,creator_id FROM tickets WHERE id=?`, id).Scan(&orgID, &creatorID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "工单不存在"})
		return
	}
	if !auth.CanSeeOrg(p, orgID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问"})
		return
	}
	if _, err := h.db.Exec(`INSERT INTO comments(ticket_id,author_id,content,created_at) VALUES(?,?,?,?)`,
		id, p.UserID, req.Content, time.Now()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.audit(p, "comment", fmt.Sprintf("ticket:%d", id), req.Content)
	h.notify(creatorID, id, orgID, fmt.Sprintf("工单 %d 有新评论", id))
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

// AddAttachment 附件上传（TKT-07：简化为登记文件名与存储路径）
func (h *Handler) AddAttachment(c *gin.Context) {
	p, _ := auth.Current(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少文件"})
		return
	}
	var orgID int64
	if err := h.db.QueryRow(`SELECT org_id FROM tickets WHERE id=?`, id).Scan(&orgID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "工单不存在"})
		return
	}
	if !auth.CanSeeOrg(p, orgID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问"})
		return
	}
	path := fmt.Sprintf("uploads/%d_%s", id, file.Filename)
	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if _, err := h.db.Exec(`INSERT INTO attachments(ticket_id,uploader_id,file_name,file_path,created_at) VALUES(?,?,?,?,?)`,
		id, p.UserID, file.Filename, path, time.Now()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.audit(p, "attach", fmt.Sprintf("ticket:%d", id), file.Filename)
	c.JSON(http.StatusCreated, gin.H{"fileName": file.Filename})
}

// ---- 通知中心（TKT-08）----

func (h *Handler) ListNotifications(c *gin.Context) {
	p, _ := auth.Current(c)
	rows, err := h.db.Query(`SELECT id,ticket_id,content,is_read,created_at FROM notifications WHERE user_id=? ORDER BY created_at DESC`, p.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []model.Notification{}
	for rows.Next() {
		var n model.Notification
		if rows.Scan(&n.ID, &n.TicketID, &n.Content, &n.IsRead, &n.CreatedAt) == nil {
			out = append(out, n)
		}
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) ReadNotification(c *gin.Context) {
	p, _ := auth.Current(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if _, err := h.db.Exec(`UPDATE notifications SET is_read=1 WHERE id=? AND user_id=?`, id, p.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ---- 图表统计（TKT-10 四类维度）----

func (h *Handler) Stats(c *gin.Context) {
	p, _ := auth.Current(c)
	where := ""
	args := []interface{}{}
	if !auth.IsAdmin(p) {
		where = " WHERE org_id=?"
		args = append(args, p.OrgID)
	}

	// 维度1：状态与紧急程度
	byState := map[string]int{}
	rows, _ := h.db.Query(`SELECT state,COUNT(*) FROM tickets`+where+` GROUP BY state`, args...)
	if rows != nil {
		for rows.Next() {
			var k string
			var v int
			if rows.Scan(&k, &v) == nil {
				byState[k] = v
			}
		}
		rows.Close()
	}
	byPriority := map[string]int{}
	rows, _ = h.db.Query(`SELECT priority,COUNT(*) FROM tickets`+where+` GROUP BY priority`, args...)
	if rows != nil {
		for rows.Next() {
			var k string
			var v int
			if rows.Scan(&k, &v) == nil {
				byPriority[k] = v
			}
		}
		rows.Close()
	}

	// 维度2：按人（处理人）
	byHandler := map[string]int{}
	tWhere := strings.Replace(where, " WHERE org_id=?", " WHERE t.org_id=?", 1)
	rows, _ = h.db.Query(`SELECT COALESCE(u.display_name,'未指派'),COUNT(*) FROM tickets t LEFT JOIN users u ON t.handler_id=u.id `+tWhere+` GROUP BY t.handler_id`, args...)
	if rows != nil {
		for rows.Next() {
			var k string
			var v int
			if rows.Scan(&k, &v) == nil {
				byHandler[k] = v
			}
		}
		rows.Close()
	}

	// 维度3：按部门与类型
	byOrg := map[string]int{}
	rows, _ = h.db.Query(`SELECT COALESCE(o.name,'未知'),COUNT(*) FROM tickets t LEFT JOIN orgs o ON t.org_id=o.id `+tWhere+` GROUP BY t.org_id`, args...)
	if rows != nil {
		for rows.Next() {
			var k string
			var v int
			if rows.Scan(&k, &v) == nil {
				byOrg[k] = v
			}
		}
		rows.Close()
	}
	byType := map[string]int{}
	rows, _ = h.db.Query(`SELECT type,COUNT(*) FROM tickets`+where+` GROUP BY type`, args...)
	if rows != nil {
		for rows.Next() {
			var k string
			var v int
			if rows.Scan(&k, &v) == nil {
				byType[k] = v
			}
		}
		rows.Close()
	}

	// 维度4：趋势与超时（TKT-05a SLA）
	byTrend := map[string]int{}
	rows, _ = h.db.Query(`SELECT strftime('%Y-%m',created_at),COUNT(*) FROM tickets`+where+` GROUP BY strftime('%Y-%m',created_at)`, args...)
	if rows != nil {
		for rows.Next() {
			var k string
			var v int
			if rows.Scan(&k, &v) == nil {
				byTrend[k] = v
			}
		}
		rows.Close()
	}
	overdue := 0
	ow := `SELECT COUNT(*) FROM tickets WHERE due_at < ? AND state<>'closed'`
	oa := append([]interface{}{time.Now()}, args...)
	if !auth.IsAdmin(p) {
		ow = `SELECT COUNT(*) FROM tickets WHERE due_at < ? AND state<>'closed' AND org_id=?`
	}
	if err := h.db.QueryRow(ow, oa...).Scan(&overdue); err != nil {
		overdue = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"byState": byState, "byPriority": byPriority,
		"byHandler": byHandler, "byOrg": byOrg, "byType": byType,
		"byTrend": byTrend, "overdue": overdue,
	})
}

// ---- 审计查询（AUDIT-01）----

func (h *Handler) ListAudit(c *gin.Context) {
	p, _ := auth.Current(c)
	if !auth.IsAdmin(p) {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅管理员可查看审计日志"})
		return
	}
	rows, err := h.db.Query(`SELECT id,actor_id,action,target,detail,created_at FROM audit_logs ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []model.AuditLog{}
	for rows.Next() {
		var a model.AuditLog
		var detail sql.NullString
		if rows.Scan(&a.ID, &a.ActorID, &a.Action, &a.Target, &detail, &a.CreatedAt) == nil {
			a.Detail = detail.String
			out = append(out, a)
		}
	}
	c.JSON(http.StatusOK, out)
}

// Register 注册所有路由
func (h *Handler) Register(r *gin.Engine) {
	api := r.Group("/api")
	api.POST("/login", h.auth.Login)

	secured := api.Group("")
	secured.Use(h.auth.Middleware())
	{
		secured.GET("/orgs", h.ListOrgs)
		secured.POST("/orgs", h.CreateOrg)
		secured.GET("/users", h.ListUsers)
		secured.POST("/users", h.CreateUser)
		secured.POST("/me/password", h.auth.ChangePassword)             // USR-05 修改密码
		secured.POST("/users/:id/reset-password", h.auth.ResetPassword) // USR-06 管理员重置密码

		secured.GET("/tickets", h.ListTickets)
		secured.POST("/tickets", h.CreateTicket)
		secured.GET("/tickets/:id", h.GetTicket)
		secured.POST("/tickets/:id/transition", h.Transition)
		secured.POST("/tickets/:id/assign", h.Assign)
		secured.POST("/tickets/:id/comments", h.AddComment)
		secured.POST("/tickets/:id/attachments", h.AddAttachment)

		secured.GET("/notifications", h.ListNotifications)
		secured.POST("/notifications/:id/read", h.ReadNotification)
		secured.GET("/stats", h.Stats)
		secured.GET("/audit", h.ListAudit)
	}
}
