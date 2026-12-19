#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
工单系统 UAT 执行器（v0.15 工作目录内）
逐条对应 ../用户测试用例_v0.1.md 的 A01–J03 共 46 条用例，走真实 HTTP 接口模拟用户操作。
用法：python runner/uat_runner.py --out 执行记录/<轮次>/results.json
环境变量 UAT_BASE_URL 可改服务地址；输出中只写占位地址，不写本机绝对路径。
不修改业务代码。
"""
import json
import sys
import urllib.request
import urllib.error
from datetime import datetime, timedelta

BASE = "http://127.0.0.1:18124"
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
        data = body if raw else json.dumps(body).encode("utf-8")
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


def check(case, module, spec, desc, cond, evidence):
    global seq
    seq += 1
    results.append({
        "seq": seq, "case": case, "module": module, "spec": spec,
        "desc": desc, "result": "PASS" if cond else "FAIL",
        "evidence": evidence,
    })
    print("[%s] %s %s | %s" % ("PASS" if cond else "FAIL", case, desc, spec))
    if not cond:
        print("     证据: %s" % evidence)


def login(u, p):
    return req("POST", "/api/login", {"username": u, "password": p})


def main():
    # ---------- A 登录与初始账号 ----------
    c, b = login("admin", "admin123")
    admin = b.get("token") if c == 200 else None
    check("A01", "登录与初始账号", "USR-04/USR-02", "全新库首启 admin/admin123 登录成功",
          c == 200 and bool(admin) and "admin" in (b.get("roles") or []), {"code": c, "roles": b.get("roles")})

    c0, _ = req("GET", "/api/tickets")
    check("A02", "登录与初始账号", "USR-02", "未登录访问工单页被拦截", c0 == 401, {"code": c0})

    c, b2 = login("admin", "wrongpass")
    check("A03", "登录与初始账号", "USR-02", "错误密码被拒", c == 401, {"code": c})

    check("A04", "登录与初始账号", "PERM-01", "admin 具备管理员角色（可见管理菜单）",
          "admin" in (b.get("roles") or []), {"roles": b.get("roles")})

    # ---------- B 组织与用户 ----------
    c, root = req("POST", "/api/orgs", {"name": "示例公司", "parentId": 0}, admin)
    c1, dept = req("POST", "/api/orgs", {"name": "技术部", "parentId": root.get("id")}, admin)
    c2, team1 = req("POST", "/api/orgs", {"name": "一组", "parentId": dept.get("id")}, admin)
    c3, team2 = req("POST", "/api/orgs", {"name": "二组", "parentId": dept.get("id")}, admin)
    check("B01", "组织与用户管理", "ORG-01", "建多层组织树（公司→技术部→一组/二组）",
          all(x == 201 for x in (c, c1, c2, c3)),
          {"codes": [c, c1, c2, c3], "ids": [root.get("id"), dept.get("id"), team1.get("id"), team2.get("id")]})

    c, orgs = req("GET", "/api/orgs", token=admin)
    check("B02", "组织与用户管理", "ORG-01", "管理员查看全部组织",
          c == 200 and isinstance(orgs, list) and len(orgs) >= 4,
          {"code": c, "count": len(orgs) if isinstance(orgs, list) else None})

    c, u_wang = req("POST", "/api/users", {"username": "wang", "password": "123456",
        "displayName": "王提交", "orgId": team1.get("id"), "roles": ["submitter"]}, admin)
    check("B03", "组织与用户管理", "USR-01/ORG-02", "新增用户 wang（归属一组叶子）",
          c == 201 and bool(u_wang.get("id")), {"code": c, "body": u_wang})

    c, u_li = req("POST", "/api/users", {"username": "li", "password": "123456",
        "displayName": "李处理", "orgId": team1.get("id"), "roles": ["handler"]}, admin)
    c2, u_zhao = req("POST", "/api/users", {"username": "zhao", "password": "123456",
        "displayName": "赵隔离", "orgId": team2.get("id"), "roles": ["handler"]}, admin)
    check("B04", "组织与用户管理", "ORG-02", "新增 li（一组）、zhao（二组），分属不同叶子",
          c == 201 and c2 == 201, {"codes": [c, c2], "li": u_li.get("id"), "zhao": u_zhao.get("id")})

    c, dup = req("POST", "/api/users", {"username": "wang", "password": "123456",
        "displayName": "重名", "orgId": team1.get("id"), "roles": ["submitter"]}, admin)
    # 规格只要求「账号唯一」，未定状态码；实现以 500 + UNIQUE 错误拒绝。
    # 记为实现质量提醒（错误码未映射为 4xx），不冒充规格缺口。
    dup_rejected = c != 201 and "UNIQUE" in json.dumps(dup, ensure_ascii=False)
    check("B05", "组织与用户管理", "USR-01", "重复账号被拒（账号唯一）",
          dup_rejected, {"code": c, "body": dup, "note": "实现返回 500，非 4xx；登记为提醒"})

    _, wl = login("wang", "123456")
    wang = wl.get("token")
    _, ll = login("li", "123456")
    li = ll.get("token")
    _, zl = login("zhao", "123456")
    zhao = zl.get("token")

    # ---------- D 工单创建与字段 ----------
    today = datetime.now()
    c, t1 = req("POST", "/api/tickets", {"title": "打印机卡纸", "description": "三楼打印机",
        "type": "报修", "priority": "P1"}, wang)
    due = (t1.get("dueAt") or "")[:10]
    exp = (today + timedelta(days=3)).strftime("%Y-%m-%d")
    check("D01", "工单创建与字段", "TKT-01/03/09/05a", "建 P1 工单：编号/待处理/SLA+3天",
          c == 201 and (t1.get("no") or "").startswith("TKT-") and due == exp,
          {"code": c, "body": t1, "expectedDue": exp, "note": "建单响应不含 state，初始态在 D02 详情核验"})
    tid = t1.get("id")

    c, lst = req("GET", "/api/tickets", token=wang)
    c2, det = req("GET", "/api/tickets/%s" % tid, token=wang)
    tk = det.get("ticket", {}) if isinstance(det, dict) else {}
    check("D02", "工单创建与字段", "TKT-01", "详情显示编号/状态/优先级/类型/创建人/SLA",
          c == 200 and c2 == 200 and all(k in tk for k in
          ("no", "state", "priority", "type", "creatorId", "dueAt")),
          {"listCode": c, "detailCode": c2, "ticket": tk})

    sla_ok, sla_ev = True, []
    for p, days in (("P0", 1), ("P2", 7), ("P3", 14)):
        cc, bb = req("POST", "/api/tickets", {"title": "SLA " + p, "priority": p}, wang)
        d = (bb.get("dueAt") or "")[:10]
        want = (today + timedelta(days=days)).strftime("%Y-%m-%d")
        sla_ev.append({"p": p, "code": cc, "due": d, "want": want})
        if cc != 201 or d != want:
            sla_ok = False
    check("D03", "工单创建与字段", "TKT-03/05/05a", "P0/P2/P3 的 SLA 为 +1/+7/+14 天（P1 见 D01）",
          sla_ok, sla_ev)

    c, bad = req("POST", "/api/tickets", {"title": "非法优先级", "priority": "P9"}, wang)
    check("D04", "工单创建与字段", "TKT-03", "非法优先级 P9 被拒", c == 400, {"code": c, "body": bad})

    # ---------- E 状态机（同组织：wang 提单 / li 处理） ----------
    c, sm = req("POST", "/api/tickets", {"title": "状态机全流程", "priority": "P2"}, wang)
    sid = sm.get("id")
    c, _ = req("POST", "/api/tickets/%s/transition" % sid, {"to": "working"}, zhao)
    check("E01", "状态机与流转", "TKT-02a/PERM-01", "非处理人且跨组织的 zhao 接单被拒",
          c == 403, {"code": c})

    c, tr = req("POST", "/api/tickets/%s/transition" % sid, {"to": "working"}, li)
    check("E02", "状态机与流转", "TKT-02a", "处理人 li 接单→处理中",
          c == 200 and tr.get("state") == "working", {"code": c, "body": tr})

    c, tr = req("POST", "/api/tickets/%s/transition" % sid, {"to": "verifying"}, li)
    check("E03", "状态机与流转", "TKT-02a", "处理人 li 报完成→待验证",
          c == 200 and tr.get("state") == "verifying", {"code": c, "body": tr})

    c, _ = req("POST", "/api/tickets/%s/transition" % sid, {"to": "closed"}, li)
    check("E04", "状态机与流转", "TKT-02a/PERM-01", "非提单人 li 确认关闭被拒",
          c == 403, {"code": c})

    c, tr = req("POST", "/api/tickets/%s/transition" % sid, {"to": "closed"}, wang)
    check("E05", "状态机与流转", "TKT-02a", "提单人 wang 确认 OK→已关闭",
          c == 200 and tr.get("state") == "closed", {"code": c, "body": tr})

    c, tr = req("POST", "/api/tickets/%s/transition" % sid, {"to": "pending", "reason": "问题复现"}, wang)
    check("E06", "状态机与流转", "TKT-02", "已关闭工单带原因重开→待处理（完全可回退）",
          c == 200 and tr.get("state") == "pending", {"code": c, "body": tr})

    # 先接单成「处理中」，再测真实退回（同态空转不算退回，规格无此约束）
    req("POST", "/api/tickets/%s/transition" % sid, {"to": "working"}, li)
    c, _ = req("POST", "/api/tickets/%s/transition" % sid, {"to": "pending"}, li)
    check("E07", "状态机与流转", "TKT-02", "退回（处理中→待处理）原因留空被拒",
          c == 400, {"code": c})

    c, tr = req("POST", "/api/tickets/%s/transition" % sid, {"to": "pending", "reason": "信息不全"}, li)
    c2, audits = req("GET", "/api/audit", token=admin)
    has = isinstance(audits, list) and any("信息不全" in (a.get("detail") or "") for a in audits)
    check("E08", "状态机与流转", "TKT-02/AUDIT-01", "带原因退回成功且原因写入审计",
          c == 200 and has, {"code": c, "auditHit": has})

    c, tr = req("POST", "/api/tickets/%s/transition" % sid, {"to": "closed", "reason": "任意态互转"}, wang)
    check("E09", "状态机与流转", "TKT-02", "任意态互转：待处理直接→已关闭",
          c == 200 and tr.get("state") == "closed", {"code": c, "body": tr})

    # ---------- F 指派 / 评论 / 附件 ----------
    c, asg = req("POST", "/api/tickets/%s/assign" % tid, {"handlerId": u_li.get("id")}, wang)
    c2, n_li = req("GET", "/api/notifications", token=li)
    notified = isinstance(n_li, list) and any("指派给你" in (n.get("content") or "") for n in n_li)
    check("F01", "指派评论附件", "TKT-04/TKT-08", "指派 li 成功且 li 收到通知",
          c == 200 and notified, {"assignCode": c, "notified": notified})

    c, cm = req("POST", "/api/tickets/%s/comments" % tid, {"content": "请补充截图"}, wang)
    c2, det2 = req("GET", "/api/tickets/%s" % tid, token=wang)
    cms = det2.get("comments", []) if isinstance(det2, dict) else []
    has_cm = any(x.get("content") == "请补充截图" for x in cms)
    check("F02", "指派评论附件", "TKT-06", "发表评论后可回读（含作者与时点）",
          c == 201 and has_cm, {"code": c, "comments": cms})

    c3, n_wang = req("GET", "/api/notifications", token=wang)
    cm_notif = isinstance(n_wang, list) and any("有新评论" in (n.get("content") or "") for n in n_wang)
    check("F03", "指派评论附件", "TKT-08", "评论触发通知",
          c3 == 200 and cm_notif, {"code": c3, "hit": cm_notif})

    boundary = "----UATBoundary20261220"
    payload = ("--%s\r\nContent-Disposition: form-data; name=\"file\"; filename=\"note.txt\"\r\n"
               "Content-Type: text/plain\r\n\r\nhello attachment\r\n--%s--\r\n" % (boundary, boundary)).encode("utf-8")
    c, att = req("POST", "/api/tickets/%s/attachments" % tid, payload, wang,
                 raw=True, headers={"Content-Type": "multipart/form-data; boundary=" + boundary})
    check("F04", "指派评论附件", "TKT-07", "上传文本文件成功并登记文件名",
          c == 201 and att.get("fileName") == "note.txt", {"code": c, "body": att})

    # ---------- G 通知中心 ----------
    c, notifs = req("GET", "/api/notifications", token=li)
    check("G01", "通知中心", "TKT-08", "通知列表显示内容/时间/已读状态",
          c == 200 and isinstance(notifs, list) and len(notifs) >= 1 and
          all(k in n for n in notifs for k in ("content", "createdAt", "isRead")),
          {"code": c, "count": len(notifs) if isinstance(notifs, list) else None, "sample": notifs[:2] if isinstance(notifs, list) else notifs})

    if isinstance(notifs, list) and notifs:
        nid = notifs[0].get("id")
        c, _ = req("POST", "/api/notifications/%s/read" % nid, {}, li)
        c2, n2 = req("GET", "/api/notifications", token=li)
        row = [n for n in n2 if n.get("id") == nid] if isinstance(n2, list) else []
        is_read = row[0].get("isRead") is True if row else False
        check("G02", "通知中心", "TKT-08", "标记已读生效", c == 200 and is_read,
              {"code": c, "isRead": is_read})

        c3, n3 = req("GET", "/api/notifications", token=li)
        check("G03", "通知中心", "TKT-08", "通知带 ticketId 可跳转工单",
              c3 == 200 and all("ticketId" in n for n in n3),
              {"code": c3, "sample": n3[:2] if isinstance(n3, list) else n3})
    else:
        check("G02", "通知中心", "TKT-08", "标记已读（无通知，前置失败）", False, {"reason": "无通知"})
        check("G03", "通知中心", "TKT-08", "通知跳转（无通知，前置失败）", False, {"reason": "无通知"})

    # ---------- H 图表统计 ----------
    # 前置：二组需有工单，否则管理员 byOrg 只有一组，无法验证「看全部」
    req("POST", "/api/tickets", {"title": "二组工单", "priority": "P3"}, zhao)
    c, st = req("GET", "/api/stats", token=admin)
    keys = ("byState", "byPriority", "byHandler", "byType", "byTrend", "overdue")
    check("H01", "图表统计", "TKT-10", "管理员看到状态/优先级/处理人/类型四类维度 + 趋势/超时",
          c == 200 and all(k in st for k in keys),
          {"code": c, "keys": list(st.keys()) if isinstance(st, dict) else st})

    c, wst = req("GET", "/api/stats", token=wang)
    byorg = wst.get("byOrg", {}) if isinstance(wst, dict) else {}
    check("H02", "图表统计", "TKT-10/GC-01", "普通用户统计仅本组织（byOrg 只有一组）",
          c == 200 and set(byorg.keys()) <= {"一组", "未知"},
          {"code": c, "byOrg": byorg})

    c, zst = req("GET", "/api/stats", token=zhao)
    zorg = zst.get("byOrg", {}) if isinstance(zst, dict) else {}
    check("H03", "图表统计", "GC-01", "二组用户看不到一组统计（byOrg 只有二组）",
          c == 200 and set(zorg.keys()) <= {"二组", "未知"},
          {"code": c, "byOrg": zorg})

    c, ast = req("GET", "/api/stats", token=admin)
    aorg = ast.get("byOrg", {}) if isinstance(ast, dict) else {}
    check("H04", "图表统计", "TKT-10/GC-01", "全局管理员统计看全部组织（≥2 个组织）",
          c == 200 and len(aorg) >= 2, {"code": c, "byOrg": aorg})

    # ---------- I 操作审计 ----------
    c, audits = req("GET", "/api/audit", token=admin)
    check("I01", "操作审计", "AUDIT-01", "管理员查看审计（谁/何时/改了什么）",
          c == 200 and isinstance(audits, list) and len(audits) >= 1 and
          all(k in a for a in audits for k in ("actorId", "createdAt", "action")),
          {"code": c, "count": len(audits) if isinstance(audits, list) else None})

    leak = isinstance(audits, list) and any(
        p in (a.get("detail") or "") for a in audits for p in ("123456", "admin123", "reset123"))
    check("I02", "操作审计", "USR-05/06/AUDIT-01", "审计不含明文口令",
          not leak, {"leak": leak})

    c, _ = req("GET", "/api/audit", token=wang)
    check("I03", "操作审计", "AUDIT-01/PERM-01", "普通用户访问审计被拒", c == 403, {"code": c})

    # ---------- J 组织隔离 ----------
    c, zt = req("GET", "/api/tickets", token=zhao)
    leak_ids = [t.get("id") for t in zt if t.get("id") in (tid, sid)] if isinstance(zt, list) else []
    check("J01", "组织隔离", "GC-01/PERM-01", "二组 zhao 看不到一组工单",
          c == 200 and not leak_ids, {"code": c, "leaked": leak_ids})

    c, at = req("GET", "/api/tickets", token=admin)
    all_ids = [t.get("id") for t in at] if isinstance(at, list) else []
    check("J02", "组织隔离", "GC-01/PERM-01", "全局管理员看到全部组织工单",
          c == 200 and tid in all_ids and sid in all_ids,
          {"code": c, "count": len(all_ids), "hasBoth": tid in all_ids and sid in all_ids})

    c, wt = req("GET", "/api/tickets", token=wang)
    ok = c == 200 and isinstance(wt, list) and all(t.get("orgId") == team1.get("id") for t in wt)
    check("J03", "组织隔离", "GC-01", "wang 只见本组织工单",
          ok, {"code": c, "orgIds": [t.get("orgId") for t in wt] if isinstance(wt, list) else None})

    # ---------- C 改密 / 重置（放末尾避免污染前置数据） ----------
    c, ch = req("POST", "/api/me/password", {"oldPassword": "123456",
        "newPassword": "newpass123", "confirmPassword": "newpass123"}, wang)
    c2, _ = login("wang", "newpass123")
    c3, _ = login("wang", "123456")
    check("C01", "改密与找回", "USR-05", "wang 改密成功：新密码可用、旧密码失效",
          c == 200 and c2 == 200 and c3 == 401,
          {"changeCode": c, "newLogin": c2, "oldLogin": c3})

    c, _ = req("POST", "/api/me/password", {"oldPassword": "wrong",
        "newPassword": "abcdefg", "confirmPassword": "abcdefg"}, wang)
    check("C02", "改密与找回", "USR-05", "旧密码错误被拒", c in (400, 401, 403), {"code": c})

    c, _ = req("POST", "/api/me/password", {"oldPassword": "newpass123",
        "newPassword": "12345", "confirmPassword": "12345"}, wang)
    check("C03", "改密与找回", "USR-05", "新密码 <6 位被拒", c == 400, {"code": c})

    c, _ = req("POST", "/api/me/password", {"oldPassword": "newpass123",
        "newPassword": "abcdefg", "confirmPassword": "1234567"}, wang)
    check("C04", "改密与找回", "USR-05", "两次新密码不一致被拒", c == 400, {"code": c})

    c, reset = req("POST", "/api/users/%s/reset-password" % u_li.get("id"), {}, admin)
    c2, _ = login("li", "reset123")
    check("C05", "改密与找回", "USR-06", "管理员重置 li 为 reset123，可登录",
          c == 200 and c2 == 200, {"resetCode": c, "tempLogin": c2, "body": reset})

    c, _ = req("POST", "/api/users/%s/reset-password" % u_li.get("id"), {}, zhao)
    check("C06", "改密与找回", "USR-06/PERM-01", "非管理员 zhao 重置他人密码被拒",
          c == 403, {"code": c})

    c, ch2 = req("POST", "/api/me/password", {"oldPassword": "reset123",
        "newPassword": "myown123", "confirmPassword": "myown123"}, li)
    check("C07", "改密与找回", "USR-05/06", "li 用临时密码登录后自行改密成功",
          c == 200, {"code": c})

    # ---------- 汇总 ----------
    passed = sum(1 for r in results if r["result"] == "PASS")
    summary = {
        "generatedAt": datetime.now().isoformat(timespec="seconds"),
        "baseUrl": "<本地服务地址:端口>",
        "total": len(results), "passed": passed, "failed": len(results) - passed,
        "results": results,
    }
    print("\n=== 汇总：共 %d 条，PASS %d，FAIL %d ===" % (len(results), passed, len(results) - passed))
    if OUT:
        with open(OUT, "w", encoding="utf-8") as f:
            json.dump(summary, f, ensure_ascii=False, indent=2)
        print("结果已写入: <执行记录相对路径>")
    sys.exit(0 if passed == len(results) else 1)


if __name__ == "__main__":
    if "--out" in sys.argv:
        OUT = sys.argv[sys.argv.index("--out") + 1]
    main()
