# 工单系统 · 用户测试用例（独立目录）

> 供系统使用人员手工测试 + 可复现的自动执行。不属于规格、不进投影基准。
> 按规格 v0.13（37 条 / 基准 36 条）编写，13 个功能模块、46 条用例，覆盖除 MOB-01 外的全部用户可见功能。

## 目录

```
工单系统_用户测试用例_v0.1/
├── README.md                     本说明
├── 用户测试用例_v0.1.md          用例正文（从用户视角：做什么/看到什么）
├── runner/
│   └── uat_runner.py             自动执行脚本（走 HTTP 接口，逐条判定）
└── 执行记录/
    └── UAT-20261219-01/
        ├── 测试报告_UAT-20261219-01.md   测试报告（51 条全 PASS）
        ├── results.json                  逐条证据（code/body）
        └── databases/uat.db              测试库副本
```

## 手工测试

打开 `用户测试用例_v0.1.md`，按模块 A–L 逐条操作。判定口径：预期全满足＝PASS；任一不满足＝FAIL（记录实际，不掩盖）；环境限制无法执行＝SKIP（注明原因）。

## 自动复现

在独立端口与专用库上启动服务（不占用 8080 旧进程）：

```bash
cd ../工单系统_投影_go_vue/backend
export SPECX_DEMO_DB_PATH="<本目录>/执行记录/<轮次>/databases/uat.db"
export TICKET_JWT_SECRET=uat_secret_20261219
export TICKET_LISTEN_ADDR=:18123
./ticket-server.exe
```

另开终端执行：

```bash
cd 工单系统_用户测试用例_v0.1
python runner/uat_runner.py --out 执行记录/UAT-20261219-01/results.json
```

> 复现前删掉旧 `uat.db` 以得到干净库（否则历史数据会干扰首启建号/SLA 等断言）。

## 与单元测试的关系

- 本目录＝**用户视角验收测试（UAT）**：从使用者角度走完整业务流。
- `工单系统_投影_go_vue/docs/测试报告/TR-xxxx`＝**代码级单元测试**：验证函数与接口。
- 两者口径不同、互不替代，均按"一次一档"留痕。

*用户测试用例 · v0.1 · 2026-12-19*
