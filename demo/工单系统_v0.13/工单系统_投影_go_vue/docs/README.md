# 工单系统 · 投影工程

> 由 `工单系统_规格_v0.13` 按 specx 规范投影，当前 **37 条 / 基准 36 条**（排除 MOB-01 小程序后置），**无版本错位**。
> 技术栈：后端 Go + Gin + **SQLite 本地数据库**；前端 Vue 3 + TypeScript + Element Plus + ECharts。
> 演进：17:09 MySQL→SQLite（单机）；17:22 生产变量改名 `SPECX_DEMO_DB_PATH` + 按轮次隔离测试库；17:46 USR-04 初始管理员；17:52 USR-05 修改密码 / USR-06 找回密码（简单方案）。

## 目录

```
工单系统_投影_go_vue/
├── backend/                  Go 后端
│   ├── main.go               入口
│   ├── go.mod
│   ├── internal/
│   │   ├── config/           生产环境变量读取 SPECX_DEMO_DB_PATH（ENV-08）
│   │   ├── db/               SQLite 打开建表 + SeedAdmin 首启建管理员（ENV-04 / USR-04）
│   │   ├── model/            领域实体
│   │   ├── auth/             认证、RBAC（USR-02/03）、改密/重置（USR-05/06）
│   │   ├── handler/          HTTP 接口（工单域/通知/统计/审计）+ HTTP 实测
│   │   └── testutil/         按轮次独立隔离的测试库管理（ENV-08）
│   ├── migrations/001_init.sql
│   └── testdata/runs/        固定测试轮次目录（仅完成态 .db，保留可查）
├── frontend/                 Vue 3 前端
│   └── src/views/            登录/工单/通知/统计/修改密码/管理
└── docs/
    ├── 投影日志.md           历次投影记录（版本、基准、结果、P11 补充项）
    ├── 测试报告/             一次一档：TR-YYYYMMDD-NN/测试报告_TR-YYYYMMDD-NN.md
    │   ├── TR-20261219-01/   报告 + databases/ 测试库副本（MySQL→SQLite 轮次）
    │   ├── TR-20261219-02/   报告 + databases/ 测试库副本（密码管理轮次）
    │   └── TR-20261219-03/   报告 + databases/ 测试库副本（留痕口径收紧轮次）
    ├── 环境变量说明.md
    └── README.md
```

## 启动（零中间件）

```bash
# 后端：默认在可执行文件同目录创建 ticket.db
export TICKET_JWT_SECRET=your_random_secret
cd backend
go run .
# 或运行已编译的 ./ticket-server.exe
```

指定生产数据库路径：`export SPECX_DEMO_DB_PATH=D:/data/tickets.db`（仅生产用，详见 `docs/环境变量说明.md`）。

```bash
# 前端
cd frontend
npm install
npm run dev
```

浏览器打开 Vite 提示的地址（默认 http://localhost:5173）。

> 首次启动、数据库无任何用户时自动创建固定管理员 `admin` / `admin123`（USR-04），日志会提示及时改密；已有用户不覆盖不重置。登录后到「修改密码」自查改密；忘记密码联系管理员在「管理 → 用户管理 → 重置密码」重置为临时密码 `reset123`。

## 验证状态

| 项 | 状态 |
|---|---|
| Go 后端编译 | 通过（go build） |
| Go 静态检查 | 通过（go vet） |
| Go 单测（config / db / auth / handler / model / testutil） | 通过：12 项测试，含 SQLite 落盘、9 表建表、SQL 方言、端到端 HTTP 流程、初始管理员、改密/重置、轮次隔离与生产变量隔离 |
| 可执行文件实跑 | 通过：默认路径生成 `ticket.db`；`SPECX_DEMO_DB_PATH` 覆盖生效；旧名被忽略；首次启动自动建 admin 并提示改密 |
| 前端类型检查 + 构建 | 通过（vue-tsc + vite build） |

### 测试复现

```bash
cd backend
SPECX_TEST_ROUND=20261219_pwd01 go test -v ./...
```

测试库固定落在 `backend/testdata/runs/<轮次>/<测试名>.db`，**仅保留测试实际写入完成后的 `.db`**（不建空占位、不写 `.meta.json`、不写轮次 `README.md`）；保留不清理，按轮次独立可查。测试不读 `SPECX_DEMO_DB_PATH`。
每次测试完成后：在 `docs/测试报告/TR-YYYYMMDD-NN/` 新建独立报告 `测试报告_TR-YYYYMMDD-NN.md`，并把该次测试库文件**复制**到同目录 `databases/` 留痕（一次一档、互不覆盖）。

## 已实现的规格条目（36 条基准）

- 需求层：通用工单引擎、底座四项、Web 前端、密码认证预留
- 底座：多层组织树、用户归属、RBAC 三角色、组织数据隔离、操作审计、首启初始管理员（USR-04）、修改密码（USR-05）、管理员重置密码/找回（USR-06）
- 工单域：工单字段、四态状态机+完全可回退、三态推进责任、优先级、人工指派、SLA 阈值、评论、附件、轻量通知中心、工单类型可配置、图表统计四类维度
- 技术：Go、SQLite 本地数据库、单机运行、备份策略（见规格，备份作业由部署侧执行）、等保二级设计约束、Vue 3 技术栈、`SPECX_DEMO_DB_PATH` 生产路径配置 + 按轮次隔离测试库

## 未纳入本版（规格明确后置或未定）

- 微信小程序（MOB-01 后置）
- 第三方/微信登录具体渠道（USR-03 仅预留）
- 图表统计可见角色（REM-08 已于 17:46 裁决：按 GC-01 组织隔离，管理员看全部；与当前实现一致）
- 底座其余模块（REM-05 未列举）
