# sub2api 项目开发指南

> 本文档记录项目环境配置、常见坑点和注意事项，供 Claude Code 和团队成员参考。

## 一、项目基本信息

| 项目 | 说明 |
|------|------|
| **上游仓库** | Wei-Shaw/sub2api |
| **Fork 仓库** | bayma888/sub2api-bmai |
| **技术栈** | Go 后端 (Ent ORM + Gin) + Vue3 前端 (pnpm) |
| **数据库** | PostgreSQL 16 + Redis |
| **包管理** | 后端: go modules, 前端: **pnpm**（不是 npm） |

## 二、本地环境配置

### PostgreSQL 16 (Windows 服务)

| 配置项 | 值 |
|--------|-----|
| 端口 | 5432 |
| psql 路径 | `C:\Program Files\PostgreSQL\16\bin\psql.exe` |
| pg_hba.conf | `C:\Program Files\PostgreSQL\16\data\pg_hba.conf` |
| 数据库凭据 | user=`sub2api`, password=`sub2api`, dbname=`sub2api` |
| 超级用户 | user=`postgres`, password=`postgres` |

### Redis

| 配置项 | 值 |
|--------|-----|
| 端口 | 6379 |
| 密码 | 无 |

### 开发工具

```bash
# 与 CI 对齐，使用 Go 1.27.5 和 Node.js 24
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0
npm install -g pnpm@11.21.0
pnpm --dir frontend install --frozen-lockfile
```

## 三、CI/CD 流水线

### GitHub Actions Workflows

| Workflow | 触发条件 | 检查内容 |
|----------|----------|----------|
| **backend-ci.yml** | main 与 `codex/**` 推送、PR、手动触发 | 后端单测、集成与扩展测试、前端全量、端到端、浏览器、部署工具、构建和增量 lint |
| **security-scan.yml** | push, pull_request, 每周一 | govulncheck + gosec + pnpm audit |
| **release.yml** | tag `v*` | 构建发布（PR 不触发） |

### CI 要求

- Go 版本必须是 **1.27.5**：三个 workflow 都用 `go-version-file: backend/go.mod` 取版本，随后硬断言 `go version | grep -q 'go1.27.5'`。升级 Go 时要同时改 `backend/go.mod`、`backend-ci.yml`、`release.yml`、`security-scan.yml` 里的这句断言，**以及三个 Dockerfile 里的 Go 构建镜像**（`Dockerfile` / `deploy/Dockerfile` 的 `ARG GOLANG_IMAGE`、`backend/Dockerfile` 的 `FROM golang:`）。前者漏了 CI 会在版本校验步骤直接失败；**后者漏了 CI 不会报，而是等到有人用这些 Dockerfile 构建时才失败**（`go.mod requires go >= X (running Y; GOTOOLCHAIN=local)`）。
- 前端使用 `pnpm install --frozen-lockfile`，必须提交 `pnpm-lock.yaml`

### 本地测试命令

日常先验证改动和受影响的调用链，避免每次编辑都跑整仓。下列命令从仓库根目录分别执行。

| 变更范围 | 推荐入口 |
|---|---|
| 单个前端功能 | `pnpm --dir frontend test:run modelPlaza` 按测试文件名筛选，替换为对应模块或文件路径 |
| 不确定哪些测试引用该文件 | `pnpm --dir frontend exec vitest related --run src/api/modelPlaza.ts` 按静态依赖选取，公共入口可能选中大量文件，动态加载和源码读取需另查 |
| 单个后端功能 | `(cd backend && go test -tags=unit -run '^TestGrokCredential' ./internal/service ./internal/handler)`，按实际名称和调用方调整，并核对没有误选空集 |
| 计费、权限、订阅、迁移 | 补跑相关隔离数据库用例，验证并发、回滚、重复结算及权限边界。网关和调度另查流式、换号和超时 |
| 跨模块或公共依赖 | `pnpm --dir frontend test:run` 或 `make -C backend test-unit`，后端单测后可用 `make -C backend test-integration-fast` 补跑含集成用例的包 |
| 日常前端快测 | `make test-frontend-critical` 覆盖登录、路由、密钥、账号、管理调账、批量生图、订单、支付与关键设置。`make test-frontend` 还运行 lint 和类型检查 |
| 应用端到端 | `make test-e2e` 编译并启动真实后端，验证迁移、注册、授权、换号计费、钱包及支付退款 |
| 浏览器闭环 | `make test-browser` 重新构建前端并验证 Go 嵌入，桌面注册建密钥、后端调用扣费、手机宽度重新登录查用量 |
| 合并前本地全量 | `make test-full` 依次运行后端 unit、integration、扩展、应用端到端、增量 lint、部署工具测试、前端 lint、类型检查、全量 Vitest、构建与浏览器闭环 |

`make test` 保留后端单测、整仓严格 lint 和 `make test-frontend`。历史 lint 问题也会阻断该命令。
`make test-full` 和 CI 使用同一固定基线 `669ec02c6d720d86e3afe6a97a750dad776fad84` 检查后端新增问题，另对端到端构建标签运行 lint，本地要有该提交。
前端覆盖率用 `pnpm --dir frontend test:coverage` 单独检查，语句、分支、函数和行各要求 80%。用例全通过不保证达到该门槛。

PR 和开发分支 CI 在完整单测后按 `//go:build integration` 自动选包，包内测试全部执行。新集成用例使用这个标签。
`main` 保留 `make -C backend test-integration` 整仓检查。合并和发布前仍须完成全量回归、构建与安全检查。

### 隔离环境与外部依赖

根目录的 `make test-e2e`、`make test-browser` 和 `make test-full` 以普通用户运行，需要 Unix 系统、Go 和 PostgreSQL 服务端工具（`initdb`、`pg_ctl`、`createdb`，可经 `pg_config` 定位）。脚本在 `/tmp` 创建独立数据库，只监听临时 Unix 套接字，结束时销毁。浏览器测试另需前端依赖、Python 3 和本机 `ego-browser`。本地用临时构建目录和 Go overlay，避免改写已跟踪的 `backend/internal/web/dist`。GitHub Actions 使用独立服务、构建产物和无头 Chrome。

全量另需 Bash 4+、Redis 或 Valkey 服务端、Nginx、FFmpeg、Docker Compose、golangci-lint。先在当前 Python 环境执行 `python3 -m pip install -r .github/release-tools/requirements-release.txt`。审计、集成和调度测试各用独立缓存。扩展测试会编译 Cookie Pin 并启动本机插件进程，另跑 MCP OAuth SDK 互操作、短时会话压力和带竞争检测的 Nginx 交接。

默认端到端使用本地模型与支付模拟服务，其他集成用例可能访问公共网络。`make -C backend test-e2e-live` 单独运行，需明确指定 `BASE_URL` 及 `CLAUDE_API_KEY` 或 `GEMINI_API_KEY`，可能产生真实费用。生产数据克隆、签名插件包和需要外部凭据的可选用例不属于默认全量。

**只使用可丢弃的测试实例。** CI 给单测分配独立 PostgreSQL 和 Redis。直接运行后端单测时，缺少以下配置会跳过相应专项。

| 专项 | 配置 |
|---|---|
| 受限管理员、签到、会员、排行榜等 | `SCOPED_ADMIN_TEST_DSN`，libpq 键值格式，需要建 schema 权限 |
| 企业 | `ENTERPRISE_TEST_DSN`，libpq 键值格式，需要建库权限 |
| 探测、账号状态和迁移等 | `SUB2API_PROBE_TEST_SOCKET` 为名为 `probe-pg-sock` 的绝对目录，`SUB2API_PROBE_TEST_PORT` 指定端口，需要建库权限 |
| 提示词审计 | `PROMPT_AUDIT_TEST_POSTGRES_DSN` 和 `PROMPT_AUDIT_TEST_REDIS_ADDR`，**审计测试会清表，必须单独建库** |

集成测试使用 Docker，或同时指定 `SUB2API_TEST_POSTGRES_SOCKET`
和 `SUB2API_TEST_REDIS_SOCKET` 的绝对路径。前者是 Unix 套接字目录，需预建 `sub2api_test` 并允许建库，
后者是隔离 Redis 的套接字文件。其他可选环境用例用 `go test -v` 查看跳过原因。

```bash
# 后端单元测试
make -C backend test-unit

# 后端集成测试
make -C backend test-integration

# 代码质量检查
(cd backend && golangci-lint run ./...)

# 前端依赖安装（必须用 pnpm）
pnpm --dir frontend install --frozen-lockfile
```

## 四、常见坑点 & 解决方案

### 坑 1：pnpm-lock.yaml 必须同步提交

**问题**：`package.json` 新增依赖后，CI 的 `pnpm install --frozen-lockfile` 失败。

**原因**：上游 CI 使用 pnpm，lock 文件不同步会报错。

**解决**：
```bash
cd frontend
pnpm install  # 更新 pnpm-lock.yaml
git add pnpm-lock.yaml
git commit -m "chore: update pnpm-lock.yaml"
```

---

### 坑 2：npm 和 pnpm 的 node_modules 冲突

**问题**：之前用 npm 装过 `node_modules`，pnpm install 报 `EPERM` 错误。

**解决**：
```bash
cd frontend
rm -rf node_modules  # 或 PowerShell: Remove-Item -Recurse -Force node_modules
pnpm install
```

---

### 坑 3：PowerShell 中 bcrypt hash 的 `$` 被转义

**问题**：bcrypt hash 格式如 `$2a$10$xxx...`，PowerShell 把 `$2a` 当变量解析，导致数据丢失。

**解决**：将 SQL 写入文件，用 `psql -f` 执行：
```bash
# 错误示范（PowerShell 会吃掉 $）
psql -c "INSERT INTO users ... VALUES ('$2a$10$...')"

# 正确做法
echo "INSERT INTO users ... VALUES ('\$2a\$10\$...')" > temp.sql
psql -U sub2api -h 127.0.0.1 -d sub2api -f temp.sql
```

---

### 坑 4：psql 不支持中文路径

**问题**：`psql -f "D:\中文路径\file.sql"` 报错找不到文件。

**解决**：复制到纯英文路径再执行：
```bash
cp "D:\中文路径\file.sql" "C:\temp.sql"
psql -f "C:\temp.sql"
```

---

### 坑 5：PostgreSQL 密码重置流程

**场景**：忘记 PostgreSQL 密码。

**步骤**：
1. 修改 `C:\Program Files\PostgreSQL\16\data\pg_hba.conf`
   ```
   # 将 scram-sha-256 改为 trust
   host    all    all    127.0.0.1/32    trust
   ```
2. 重启 PostgreSQL 服务
   ```powershell
   Restart-Service postgresql-x64-16
   ```
3. 无密码登录并重置
   ```bash
   psql -U postgres -h 127.0.0.1
   ALTER USER sub2api WITH PASSWORD 'sub2api';
   ALTER USER postgres WITH PASSWORD 'postgres';
   ```
4. 改回 `scram-sha-256` 并重启

---

### 坑 6：Go interface 新增方法后 test stub 必须补全

**问题**：给 interface 新增方法后，编译报错 `does not implement interface (missing method XXX)`。

**原因**：所有测试文件中实现该 interface 的 stub/mock 都必须补上新方法。

**解决**：
```bash
# 搜索所有实现该 interface 的 struct
cd backend
grep -r "type.*Stub.*struct" internal/
grep -r "type.*Mock.*struct" internal/

# 逐一补全新方法
```

---

### 坑 7：Windows 上 psql 连 localhost 的 IPv6 问题

**问题**：psql 连 `localhost` 先尝试 IPv6 (::1)，可能报错后再回退 IPv4。

**建议**：直接用 `127.0.0.1` 代替 `localhost`。

---

### 坑 8：Windows 没有 make 命令

**问题**：CI 里用 `make test-unit`，本地 Windows 没有 make。

**解决**：直接用 Makefile 里的原始命令：
```bash
# 代替 make test-unit
go test -tags=unit ./...

# 代替 make test-integration
go test -count=1 -tags=integration ./...
```

---

### 坑 9：Ent Schema 修改后必须重新生成

**问题**：修改 `ent/schema/*.go` 后，代码不生效。

**解决**：
```bash
cd backend
go generate ./ent  # 重新生成 ent 代码（json.RawMessage 字段会生成为同类型的 jsontext.Value，属预期）
git add ent/       # 生成的文件也要提交
```

---

### 坑 10：前端测试看似正常，但后端调用失败（模型映射被批量误改）

**典型现象**：
- 前端按钮点测看起来正常；
- 实际通过 API/客户端调用时返回 `Service temporarily unavailable` 或提示无可用账号；
- 常见于 OpenAI 账号（例如 Codex 模型）在批量修改后突然不可用。

**根因**：
- OpenAI 账号编辑页默认不显式展示映射规则，容易让人误以为“没映射也没关系”；
- 但在**批量修改同时选中不同平台账号**（OpenAI + Antigravity/Gemini）时，模型白名单/映射可能被跨平台策略覆盖；
- 结果是 OpenAI 账号的关键模型映射丢失或被改坏，后端选不到可用账号。

**修复方案（按优先级）**：
1. **快速修复（推荐）**：在批量修改中补回正确的透传映射（例如 `gpt-5.3-codex -> gpt-5.3-codex-spark`）。
2. **彻底重建**：删除并重新添加全部相关账号（最稳但成本高）。

**关键经验**：
- 如果某模型已被软件内置默认映射覆盖，通常不需要额外再加透传；
- 但当上游模型更新快于本仓库默认映射时，**手动批量添加透传映射**是最简单、最低风险的临时兜底方案；
- 批量操作前尽量按平台分组，不要混选不同平台账号。

---

### 坑 11：PR 提交前检查清单

提交 PR 前务必本地验证：

- [ ] `go test -tags=unit ./...` 通过
- [ ] `go test -count=1 -tags=integration ./...` 通过
- [ ] `golangci-lint run ./...` 无新增问题
- [ ] `pnpm-lock.yaml` 已同步（如果改了 package.json）
- [ ] 所有 test stub 补全新接口方法（如果改了 interface）
- [ ] Ent 生成的代码已提交（如果改了 schema）

## 五、常用命令速查

### 数据库操作

```bash
# 连接数据库
psql -U sub2api -h 127.0.0.1 -d sub2api

# 查看所有用户
psql -U postgres -h 127.0.0.1 -c "\du"

# 查看所有数据库
psql -U postgres -h 127.0.0.1 -c "\l"

# 执行 SQL 文件
psql -U sub2api -h 127.0.0.1 -d sub2api -f migration.sql
```

### Git 操作

```bash
# 同步上游
git fetch upstream
git checkout main
git merge upstream/main
git push origin main

# 创建功能分支
git checkout -b feature/xxx

# Rebase 到最新 main
git fetch upstream
git rebase upstream/main
```

### 前端操作

```bash
# 安装依赖（必须用 pnpm）
cd frontend
pnpm install

# 开发服务器
pnpm dev

# 构建
pnpm build
```

### 后端操作

```bash
# 运行服务器
cd backend
go run ./cmd/server/

# 生成 Ent 代码
go generate ./ent

# 运行测试
go test -tags=unit ./...
go test -count=1 -tags=integration ./...

# Lint 检查
golangci-lint run ./...
```

## 六、项目结构速览

```
sub2api-bmai/
├── backend/
│   ├── cmd/server/          # 主程序入口
│   ├── ent/                 # Ent ORM 生成代码
│   │   └── schema/          # 数据库 Schema 定义
│   ├── internal/
│   │   ├── handler/         # HTTP 处理器
│   │   ├── service/         # 业务逻辑
│   │   ├── repository/      # 数据访问层
│   │   └── server/          # 服务器配置
│   ├── migrations/          # 数据库迁移脚本
│   └── config.yaml          # 配置文件
├── frontend/
│   ├── src/
│   │   ├── api/             # API 调用
│   │   ├── components/      # Vue 组件
│   │   ├── views/           # 页面视图
│   │   ├── types/           # TypeScript 类型
│   │   └── i18n/            # 国际化
│   ├── package.json         # 依赖配置
│   └── pnpm-lock.yaml       # pnpm 锁文件（必须提交）
└── .claude/
    └── CLAUDE.md            # 本文档
```

## 七、参考资源

- [上游仓库](https://github.com/Wei-Shaw/sub2api)
- [Ent 文档](https://entgo.io/docs/getting-started)
- [Vue3 文档](https://vuejs.org/)
- [pnpm 文档](https://pnpm.io/)
