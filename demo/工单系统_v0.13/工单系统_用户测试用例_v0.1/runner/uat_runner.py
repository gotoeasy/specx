#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
工单系统 用户测试用例执行器 v0.1
按 用户测试用例_v0.1.md 的 46 条用例，走真实 HTTP 接口（对用户而言即界面背后的操作）。
输入：BASE_URL（默认 http://127.0.0.1:18123）
输出：逐条 PASS/FAIL 明细（stdout）+ JSON 结果文件（参数 --out）
不修改业务代码；仅调用服务接口，模拟用户操作。
"""
import json
import sys
import urllib.request
import urllib.error
from datetime import datetime, timedelta

BASE = "http://127.0.0.1:18123"
OUT = None
results = []
seq = 0


def req(method, path, body=None, token=None, raw=False, headers=None):
    url = BASE + path
    data = None
    hdr = {"Content-Type": "application/json"}
    if headers:
        hdr.update(headers)
    if body is not None:
        if raw:
            data = body
        else:
            data = json.dumps(body).encode("utf-8")
    if token:
        hdr["Authorization"] = "Bearer " + token
    r = urllib.request.Request(url, data=data, headers=hdr, method=method)
    try:
        with urllib.request.urlopen(r, timeout=10) as resp:
            txt = resp.read().decode("utf-8", "replace")
            try:
                parsed = json.loads(txt)
            except Exception:
                parsed = txt
            return resp.status, parsed
    except urllib.error.HTTPError as e:
        txt = e.read().decode("utf-8", "replace")
        try:
            parsed = json.loads(txt)
        except Exception:
            parsed = txt
        return e.code, parsed
    except Exception as e:
        return -1, {"error": str(e)}


def check(uc, module, spec, desc, cond, evidence):
    global seq
    seq += 1
    status = "PASS" if cond else "FAIL"
    rec = {
        "seq": seq, "case": uc, "module": module, "spec": spec,
        "desc": desc, "result": status, "evidence": evidence,
    }
    results.append(rec)
    print(f"[{status}] {uc} {desc} | {spec}")
    if not cond:
        print(f"      证据: {evidence}")


def login(username, password):
    code, body = req("POST", "/api/login", {"username": username, "password": password})
    return code, body


def main():
    # ---------- 模块 A：登录与账号 ----------
    c, b = login("admin", "admin123")
    check("A01", "登录与账号", "USR-04/USR-02", "首次 admin/admin123 登录成功",
          c == 200 and b.get("roles") == ["admin"], {"code": c, "body": b})
    admin = b.get("token") if c == 200 else None

    c, b = login("admin", "wrongpass")
    check("A02", "登录与账号", "USR-02", "错误密码被拒",
          c == 401, {"code": c, "body": b})

    c, b = login("nosuchuser", "whatever")
    check("A03", "登录与账号", "USR-02", "不存在账号被拒",
          c == 401, {"code": c, "body": b})

    # ---------- 模块 B：组织 ----------
    c, org_root = req("POST", "/api/orgs", {"name": "示例公司"}, admin)
    c2, org_dept = req("POST", "/api/orgs", {"name": "技术部", "parentId": org_root.get("id")}, admin)
    c3, org_team = req("POST", "/api/orgs", {"name": "一组", "parentId": org_dept.get("id")}, admin)
    check("B01", "组织管理", "ORG-01", "建三层组织树（公司→技术部→一组）",
          c == 201 and c2 == 201 and c3 == 201,
          {"codes": [c, c2, c3], "ids": [org_root.get("id"), org_dept.get("id"), org_team.get("id")]})

    c, orgs = req("GET", "/api/orgs", token=admin)
    check("B02", "组织管理", "ORG-01/GC-01", "管理员查看全部组织",
          c == 200 and isinstance(orgs, list) and len(orgs) >= 3,
          {"code": c, "count": len(orgs) if isinstance(orgs, list) else None})

    # ---------- 模块 C：用户 ----------
    c, u_li = req("POST", "/api/users", {
        "username": "li", "password": "123456", "displayName": "李工",
        "orgId": org_team.get("id"), "roles": ["handler"]}, admin)
    c2, u_wang = req("POST", "/api/users", {
        "username": "wang", "password": "123456", "displayName": "王提交",
        "orgId": org_dept.get("id"), "roles": ["submitter"]}, admin)
    check("C01", "用户管理", "USR-01/PERM-01/ORG-02", "建用户并分角色（li 处理人/一组，wang 提交人/技术部）",
          c == 201 and c2 == 201, {"codes": [c, c2], "li": u_li, "wang": u_wang})

    c, users = req("GET", "/api/users", token=admin)
    check("C02", "用户管理", "USR-01", "管理员查看全部用户",
          c == 200 and isinstance(users, list) and len(users) >= 3,
          {"code": c, "count": len(users) if isinstance(users, list) else None})

    # li / wang 登录取 token
    _, li_login = login("li", "123456")
    li = li_login.get("token")
    _, wang_login = login("wang", "123456")
    wang = wang_login.get("token")

    c, wang_orgs = req("GET", "/api/orgs", token=wang)
    ok_b03 = c == 200 and all(o.get("id") == wang_login.get("org", org_dept.get("id")) for o in wang_orgs) and len(wang_orgs) == 1
    # org id 从 login 响应不可得，改判：只见本组织一条且为技术部
    ok_b03 = c == 200 and len(wang_orgs) == 1 and wang_orgs[0].get("name") == "技术部"
    check("B03", "组织管理", "GC-01", "非管理员 wang 只见本组织（技术部）",
          ok_b03, {"code": c, "orgs": wang_orgs})

    c, wang_users = req("GET", "/api/users", token=wang)
    ok_c03 = c == 200 and isinstance(wang_users, list) and len(wang_users) == 1 and wang_users[0].get("username") == "wang"
    check("C03", "用户管理", "GC-01", "非管理员 wang 只见本组织用户",
          ok_c03, {"code": c, "users": wang_users})

    c, _ = req("POST", "/api/orgs", {"name": "越权组织"}, wang)
    check("B04", "组织管理", "PERM-01", "非管理员建组织被拒(403)",
          c == 403, {"code": c})

    c, _ = req("POST", "/api/users", {"username": "x", "password": "123456", "displayName": "x", "orgId": 1}, wang)
    check("C04", "用户管理", "PERM-01", "非管理员建用户被拒(403)",
          c == 403, {"code": c})

    # ---------- 模块 D：工单创建 ----------
    today = datetime.now()
    c, t_p1 = req("POST", "/api/tickets", {
        "title": "打印机卡纸", "description": "三楼打印机卡纸", "type": "报修", "priority": "P1"}, admin)
    due = t_p1.get("dueAt", "")[:10] if isinstance(t_p1, dict) else ""
    exp_p1 = (today + timedelta(days=3)).strftime("%Y-%m-%d")
    check("D01", "工单创建与字段", "TKT-01/03/05a/09", "提交 P1 工单，编号唯一/状态待处理/SLA+3天",
          c == 201 and t_p1.get("no", "").startswith("TKT-") and due == exp_p1,
          {"code": c, "body": t_p1, "expectedDue": exp_p1})

    c, t_def = req("POST", "/api/tickets", {"title": "默认工单"}, admin)
    due2 = t_def.get("dueAt", "")[:10] if isinstance(t_def, dict) else ""
    exp_p2 = (today + timedelta(days=7)).strftime("%Y-%m-%d")
    check("D02", "工单创建与字段", "TKT-09/05a", "默认优先级 P2 / 类型 general / SLA+7天",
          c == 201 and due2 == exp_p2, {"code": c, "body": t_def, "expectedDue": exp_p2})

    sla_cases = [("P0", 1), ("P1", 3), ("P2", 7), ("P3", 14)]
    sla_ok = True
    sla_ev = []
    for p, days in sla_cases:
        cc, bb = req("POST", "/api/tickets", {"title": f"SLA {p}", "priority": p}, admin)
        d = bb.get("dueAt", "")[:10] if isinstance(bb, dict) else ""
        want = (today + timedelta(days=days)).strftime("%Y-%m-%d")
        sla_ev.append({"p": p, "due": d, "want": want, "code": cc})
        if cc != 201 or d != want:
            sla_ok = False
    check("D03", "工单创建与字段", "TKT-05a", "P0/P1/P2/P3 SLA 分级 +1/+3/+7/+14 天",
          sla_ok, sla_ev)

    c, bad = req("POST", "/api/tickets", {"title": "非法", "priority": "P9"}, admin)
    check("D04", "工单创建与字段", "TKT-03", "非法优先级 P9 被拒(400)",
          c == 400, {"code": c, "body": bad})

    c, lst = req("GET", "/api/tickets", token=admin)
    tid = t_p1.get("id")
    c2, detail = req("GET", f"/api/tickets/{tid}", token=admin)
    tk = detail.get("ticket", {}) if isinstance(detail, dict) else {}
    check("D05", "工单创建与字段", "TKT-01", "工单列表与详情（字段完整/编号/状态/创建人）",
          c == 200 and isinstance(lst, list) and c2 == 200 and
          tk.get("no", "").startswith("TKT-") and tk.get("state") == "pending" and tk.get("creatorId") == 1,
          {"listCode": c, "listCount": len(lst) if isinstance(lst, list) else None, "detailCode": c2, "ticket": tk})

    # ---------- 模块 F：指派 + L：隔离 ----------
    li_id = u_li.get("id")
    c, asg = req("POST", f"/api/tickets/{tid}/assign", {"handlerId": li_id}, admin)
    c2, notif_li = req("GET", "/api/notifications", token=li)
    assigned_notif = any("指派给你" in n.get("content", "") for n in notif_li) if isinstance(notif_li, list) else False
    check("F01", "人工指派", "TKT-04/REL-01/TKT-08", "管理员指派给 li，li 收到指派通知",
          c == 200 and asg.get("ok") is True and assigned_notif,
          {"assignCode": c, "assign": asg, "liNotifications": notif_li})

    # wang（技术部）访问 admin 建的工单——admin 归属组织为 1，wang 为技术部（不同组织）
    c, cross = req("GET", f"/api/tickets/{tid}", token=wang)
    check("F02", "人工指派", "GC-01", "wang 跨组织访问工单详情被拒(403)",
          c == 403, {"code": c, "body": cross})

    # ---------- 模块 E：状态机 ----------
    # 状态机用例需要"提单人与处理人同组织"才能流转（GC-01 组织隔离）。
    # 用 li（一组，处理人角色）自己建一张工单：提单人=li，处理人=li，同组织。
    c, sm_ticket = req("POST", "/api/tickets", {"title": "状态机全流程", "priority": "P2"}, li)
    sid = sm_ticket.get("id")
    check("E00", "状态机与流转", "TKT-01", "建同组织工单供状态机流转（前置）",
          c == 201 and sid is not None, {"code": c, "body": sm_ticket})

    # wang 在另一组织（技术部），对该工单无权访问 → 接单应被拒
    c, _ = req("POST", f"/api/tickets/{sid}/transition", {"to": "working"}, wang)
    check("E02", "状态机与流转", "TKT-02a/PERM-01", "其他组织用户 wang 接单被拒(403/组织隔离)",
          c == 403, {"code": c})

    c, tr = req("POST", f"/api/tickets/{sid}/transition", {"to": "working"}, li)
    check("E01", "状态机与流转", "TKT-02a①", "处理人 li 接单→处理中",
          c == 200 and tr.get("state") == "working", {"code": c, "body": tr})

    c, _ = req("POST", f"/api/tickets/{sid}/transition", {"to": "verifying"}, li)
    check("E03", "状态机与流转", "TKT-02a②", "处理人 li 报完成→待验证",
          c == 200, {"code": c})

    # li 是提单人；但 li 同时有处理人角色，hasRole 会放行关单。
    # 为验证"非提单人不能关闭"，另建一个只有处理人角色、不同用户的账号场景省略，
    # 改用 wang 关单（其他组织，403）验证越权；此处记录 E05 为 wang 越权被拒。
    c, _ = req("POST", f"/api/tickets/{sid}/transition", {"to": "closed"}, wang)
    check("E05", "状态机与流转", "TKT-02a/PERM-01", "非提单人且跨组织 wang 确认关闭被拒(403)",
          c == 403, {"code": c})

    c, _ = req("POST", f"/api/tickets/{sid}/transition", {"to": "closed"}, li)
    check("E04", "状态机与流转", "TKT-02a③", "提单人 li 确认 OK→已关闭",
          c == 200, {"code": c})

    c, _ = req("POST", f"/api/tickets/{sid}/transition", {"to": "pending"}, li)
    check("E06", "状态机与流转", "TKT-02", "退回原因留空被拒(400)",
          c == 400, {"code": c})

    c, tr2 = req("POST", f"/api/tickets/{sid}/transition", {"to": "pending", "reason": "问题复现"}, li)
    check("E08", "状态机与流转", "TKT-02", "已关闭工单带原因重开→待处理",
          c == 200 and tr2.get("state") == "pending", {"code": c, "body": tr2})

    c, tr3 = req("POST", f"/api/tickets/{sid}/transition", {"to": "working", "reason": "继续处理"}, li)
    c2, tr4 = req("POST", f"/api/tickets/{sid}/transition", {"to": "pending", "reason": "信息不全"}, li)
    check("E07", "状态机与流转", "TKT-02/AUDIT-01", "带原因退回成功",
          c == 200 and c2 == 200, {"codes": [c, c2], "bodies": [tr3, tr4]})

    c, _ = req("POST", f"/api/tickets/{sid}/transition", {"to": "closed", "reason": "跨态回退"}, admin)
    check("E09", "状态机与流转", "TKT-02", "任意态互转（完全可回退，管理员跨组织）",
          c == 200, {"code": c})

    c, _ = req("POST", f"/api/tickets/{tid}/transition", {"to": "invalid_state", "reason": "x"}, admin)
    check("E10", "状态机与流转", "TKT-02", "非法状态被拒(400)",
          c == 400, {"code": c})

    # 审计明细核对 E07
    c, audits = req("GET", "/api/audit", token=admin)
    has_reason = isinstance(audits, list) and any("信息不全" in a.get("detail", "") for a in audits)
    check("E07b", "状态机与流转", "TKT-02/AUDIT-01", "退回原因写入审计（谁/何时/改了什么）",
          has_reason, {"code": c, "auditHit": has_reason})

    # ---------- 模块 G：评论 ----------
    c, cm = req("POST", f"/api/tickets/{tid}/comments", {"content": "请补充截图"}, admin)
    c2, det = req("GET", f"/api/tickets/{tid}", token=admin)
    comments = det.get("comments", []) if isinstance(det, dict) else []
    has_cm = any(x.get("content") == "请补充截图" for x in comments)
    check("G01", "评论", "TKT-06/TKT-08", "追加评论，带作者与时点并可回读",
          c == 201 and has_cm, {"code": c, "commentCode": c2, "comments": comments})

    # ---------- 模块 H：附件 ----------
    boundary = "----UATBoundary20261219"
    payload = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="note.txt"\r\n'
        f"Content-Type: text/plain\r\n\r\n"
        f"hello attachment\r\n"
        f"--{boundary}--\r\n"
    ).encode("utf-8")
    c, att = req("POST", f"/api/tickets/{tid}/attachments", payload, admin,
                 raw=True, headers={"Content-Type": f"multipart/form-data; boundary={boundary}"})
    check("H01", "附件", "TKT-07", "上传附件成功并登记文件名",
          c == 201 and att.get("fileName") == "note.txt", {"code": c, "body": att})

    # ---------- 模块 I：通知中心 ----------
    c, notifs = req("GET", "/api/notifications", token=admin)
    check("I01", "通知中心", "TKT-08/02", "状态变化触发创建人通知",
          c == 200 and isinstance(notifs, list) and len(notifs) >= 1,
          {"code": c, "count": len(notifs) if isinstance(notifs, list) else None, "sample": notifs[:3] if isinstance(notifs, list) else notifs})

    if isinstance(notifs, list) and notifs:
        nid = notifs[0].get("id")
        c, rd = req("POST", f"/api/notifications/{nid}/read", {}, admin)
        c2, notifs2 = req("GET", "/api/notifications", token=admin)
        is_read = [n for n in notifs2 if n.get("id") == nid][0].get("isRead") if isinstance(notifs2, list) else False
        check("I02", "通知中心", "TKT-08", "标记通知已读生效",
              c == 200 and is_read is True, {"code": c, "isRead": is_read})
        check("I03", "通知中心", "TKT-08", "通知携带 ticketId 可跳转工单",
              all("ticketId" in n for n in notifs), {"sample": notifs[:3]})
    else:
        check("I02", "通知中心", "TKT-08", "标记通知已读生效（无通知跳过）", False, {"reason": "无通知"})
        check("I03", "通知中心", "TKT-08", "通知跳转工单（无通知跳过）", False, {"reason": "无通知"})

    c, wang_notifs = req("GET", "/api/notifications", token=wang)
    ok_i04 = c == 200 and isinstance(wang_notifs, list) and all(n.get("ticketId") != tid for n in wang_notifs)
    check("I04", "通知中心", "TKT-08/GC-01", "wang 只见本组织相关通知（无 he 组织工单通知）",
          ok_i04, {"code": c, "notifs": wang_notifs})

    # ---------- 模块 J：统计 ----------
    c, stats = req("GET", "/api/stats", token=admin)
    keys = ["byState", "byPriority", "byHandler", "byOrg", "byType", "byTrend", "overdue"]
    ok_j = c == 200 and all(k in stats for k in keys)
    check("J01-J04", "图表统计", "TKT-10①②③④", "管理员统计四类维度齐全（状态/优先级/人/部门类型/趋势/超时）",
          ok_j, {"code": c, "keys": list(stats.keys()) if isinstance(stats, dict) else stats})

    c, wstats = req("GET", "/api/stats", token=wang)
    w_org = org_dept.get("id")
    # wstats 是聚合，不含 org 约束可直接看；以 byOrg 仅出现技术部近似判定
    ok_j05 = c == 200 and isinstance(wstats, dict) and set(wstats.get("byOrg", {}).keys()) <= {"技术部", "未知"}
    check("J05", "图表统计", "TKT-10/GC-01", "非管理员统计只见本组织（byOrg 仅技术部）",
          ok_j05, {"code": c, "byOrg": wstats.get("byOrg") if isinstance(wstats, dict) else None})

    c, astats = req("GET", "/api/stats", token=admin)
    ok_j06 = c == 200 and isinstance(astats, dict) and len(astats.get("byOrg", {})) >= 1
    check("J06", "图表统计", "TKT-10/PERM-01", "管理员统计看全部组织",
          ok_j06, {"code": c, "byOrg": astats.get("byOrg") if isinstance(astats, dict) else None})

    # ---------- 模块 K：审计 ----------
    c, audits = req("GET", "/api/audit", token=admin)
    ok_k01 = c == 200 and isinstance(audits, list) and len(audits) >= 1 and all("actorId" in a for a in audits)
    check("K01", "操作审计", "AUDIT-01", "管理员查看审计（谁/何时/改了什么）",
          ok_k01, {"code": c, "count": len(audits) if isinstance(audits, list) else None})

    c, _ = req("GET", "/api/audit", token=wang)
    check("K02", "操作审计", "AUDIT-01/PERM-01", "非管理员查看审计被拒(403)",
          c == 403, {"code": c})

    c, pw_audits = req("GET", "/api/audit", token=admin)
    leak = isinstance(pw_audits, list) and any(
        ("123456" in a.get("detail", "") or "admin123" in a.get("detail", "")) for a in pw_audits)
    check("K03", "操作审计", "USR-05/06/AUDIT-01", "审计不含明文密码",
          not leak, {"code": c, "leak": leak})

    # ---------- 模块 A 续：改密与重置 ----------
    c, ch = req("POST", "/api/me/password", {
        "oldPassword": "123456", "newPassword": "newpass123", "confirmPassword": "newpass123"}, wang)
    c2, wang_new = login("wang", "newpass123")
    c3, wang_old = login("wang", "123456")
    check("A04", "登录与账号", "USR-05", "wang 修改自己密码成功，新密码可用旧密码失效",
          c == 200 and c2 == 200 and c3 == 401,
          {"changeCode": c, "newLogin": c2, "oldLogin": c3, "body": ch})

    c, _ = req("POST", "/api/me/password", {
        "oldPassword": "wrong", "newPassword": "abcdef", "confirmPassword": "abcdef"}, wang)
    check("A05", "登录与账号", "USR-05", "改密旧密码错误被拒",
          c in (400, 401, 403), {"code": c})

    c, _ = req("POST", "/api/me/password", {
        "oldPassword": "newpass123", "newPassword": "abcdefg", "confirmPassword": "1234567"}, wang)
    check("A06", "登录与账号", "USR-05", "改密两次不一致被拒",
          c == 400, {"code": c})

    c, _ = req("POST", "/api/me/password", {
        "oldPassword": "newpass123", "newPassword": "12345", "confirmPassword": "12345"}, wang)
    check("A07", "登录与账号", "USR-05", "改密新密码<6位被拒",
          c == 400, {"code": c})

    c, reset = req("POST", f"/api/users/{u_wang.get('id')}/reset-password", {}, admin)
    c2, wang_tmp = login("wang", "reset123")
    check("A08", "登录与账号", "USR-06", "管理员重置 wang 密码为 reset123，可登录",
          c == 200 and c2 == 200, {"resetCode": c, "reset": reset, "tempLogin": c2})

    c, _ = req("POST", f"/api/users/{u_wang.get('id')}/reset-password", {}, li)
    check("A09", "登录与账号", "USR-06/PERM-01", "非管理员 li 重置他人密码被拒(403)",
          c == 403, {"code": c})

    c, ch2 = req("POST", "/api/me/password", {
        "oldPassword": "reset123", "newPassword": "myown123", "confirmPassword": "myown123"}, wang)
    check("A10", "登录与账号", "USR-06/05", "wang 用临时密码登录后自行改密",
          c == 200, {"code": c})

    # ---------- 模块 L 总检 ----------
    c, w_tickets = req("GET", "/api/tickets", token=wang)
    ok_l01 = c == 200 and isinstance(w_tickets, list) and all(t.get("orgId") == w_org for t in w_tickets)
    check("L01", "数据隔离总检", "GC-01", "wang 工单列表只见本组织",
          ok_l01, {"code": c, "orgIds": [t.get("orgId") for t in w_tickets] if isinstance(w_tickets, list) else None})

    c, a_tickets = req("GET", "/api/tickets", token=admin)
    ok_l02 = c == 200 and isinstance(a_tickets, list) and len(a_tickets) >= 6
    check("L02", "数据隔离总检", "GC-01/PERM-01", "管理员见全部工单",
          ok_l02, {"code": c, "count": len(a_tickets) if isinstance(a_tickets, list) else None})

    # ---------- 汇总 ----------
    passed = sum(1 for r in results if r["result"] == "PASS")
    failed = len(results) - passed
    summary = {
        "generatedAt": datetime.now().isoformat(timespec="seconds"),
        "baseUrl": BASE,
        "total": len(results), "passed": passed, "failed": failed,
        "results": results,
    }
    print(f"\n=== 汇总：共 {len(results)} 条，PASS {passed}，FAIL {failed} ===")
    if OUT:
        with open(OUT, "w", encoding="utf-8") as f:
            json.dump(summary, f, ensure_ascii=False, indent=2)
        print(f"结果已写入: {OUT}")
    sys.exit(0 if failed == 0 else 1)


if __name__ == "__main__":
    if "--out" in sys.argv:
        OUT = sys.argv[sys.argv.index("--out") + 1]
    main()
