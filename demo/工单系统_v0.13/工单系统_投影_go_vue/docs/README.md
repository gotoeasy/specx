# 工单系统 · 投影工程

> 由 `工单系统_规格_v0.13` 按 specx 规范投影，投影基准 33 条（排除 MOB-01 小程序后置）。
> 技术栈：后端 Go + Gin + MySQL；前端 Vue 3 + TypeScript + Element Plus + ECharts。

## 目录

```
工单系统_投影_go_vue/
├── backend/                  Go 后端
│   ├── main.go               入口
│   ├── go.mod
│   ├── internal/
│   │   ├── config/           环境变量读取（ENV-08）
│   │   ├── db/               数据库连接与建表（ENV-04）
│   │   ├── model/            领域实体
│   │   ├── auth/             认证与 RBAC（USR-02 / PERM-01 / GC-01）
│   │   └── handler/          HTTP 接口（工单域/通知/统计/审计）
│   └── migrations/001_init.sql
├── frontend/                 Vue 3 前端
│   └── src/views/            登录/工单/通知/统计/管理
└── docs/
    ├── 投影日志.md           本次投影记录（版本、基准、结果、P11 补充项）
    ├── 环境变量说明.md
    └── README.md
```

## 启动

### 后端
```bash
# 1. 设置环境变量（见 docs/环境变量说明.md）
export TICKET_DB_HOST=127.0.0.1
export TICKET_DB_NAME=ticket_system
export TICKET_DB_USER=ticket
export TICKET_DB_PASSWORD=xxx
export TICKET_JWT_SECRET=xxx

# 2. 启动（自动建表）
cd backend
go run .
```

### 前端
```bash
cd frontend
npm install
npm run dev
```

浏览器打开 Vite 提示的地址（默认 http://localhost:5173）。

## 验证状态

| 项 | 状态 |
|---|---|
| Go 后端编译 | 通过（go build） |
| Go 静态检查 | 通过（go vet） |
| 前端类型检查 + 构建 | 通过（vue-tsc + vite build） |
| 连库运行验证 | **未执行**——本机无 MySQL 服务，需在有 MySQL 的环境按上节启动 |

## 已实现的规格条目（33 条基准）

- 需求层：通用工单引擎、底座四项、Web 前端、密码认证预留
- 底座：多层组织树、用户归属、RBAC 三角色、组织数据隔离、操作审计
- 工单域：工单字段、四态状态机+完全可回退、三态推进责任、优先级、人工指派、SLA 阈值、评论、附件、轻量通知中心、工单类型可配置、图表统计四类维度
- 技术：Go、MySQL、备份策略（见规格，备份作业由部署侧执行）、等保二级设计约束、Vue 3 技术栈、环境变量连接配置

## 未纳入本版（规格明确后置或未定）

- 微信小程序（MOB-01 后置）
- 第三方/微信登录具体渠道（USR-03 仅预留）
- 图表统计可见角色（REM-08 未裁决；当前按组织隔离，管理员可看全部，非最终裁决）
- 底座其余模块（REM-05 未列举）
