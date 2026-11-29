# 版本与合并记录

核对日期：2026-10-20。本页统一记录三个项目涉及的版本、当前同步状态和历次合并事实，产品选择见
[产品规则与上游差异](upstream-integration-policy.md)。老板 r17bm 已合入并推送；官方 v0.2.15 已按确认范围合入 main，连同运维 TPS 首 token 口径修订推送至 GitHub，并已按最小变更方式部署。各轮实际提交、制品与验证见下文；历史授权不自动扩展至新一轮。未创建正式版本标签或 GitHub Release。来源由用户在每次合并时另行指定。
用户个人要求优先于两个上游；下表中的“已确认”表示产品选择，实施仍须遵循
[升级授权流程](upstream-integration-policy.md#决策优先级与升级授权)。
当前基线与待办随进展更新；已经发生的合并和发布记录长期保留，不随完成的计划一起删除。
当前生产为 `v0.2.23+r17.16`（`25792a26aceada81bcdd5553bc747d4f5356efa4`），
北京时间 2026-11-21 10:03:45 切换验收通过。详细制品、迁移和旧槽收尾证据见[部署状态](deployment-state.md)。
此前生产于北京时间 2026-11-11 08:32:11 切到 `v0.2.17+r17.11`，完整提交
`cc4c907e1c264403e870d52367316399788fe4e1`，蓝槽接流并接管原插件/后台；08:41:28 最终核验旧连接已自然收尾。
本次已执行迁移 266/267。此前 r17.9、r17.4 及各节未部署描述保留当时事实，最新运行证据见部署状态。
此前核验的候选为 `v0.2.20+r17.12` / `b20457721a24006f3b2144bab479a3cbf2a6cffd`；2026-11-19
专项 CI、登记、最终镜像和隔离验收均通过。当时生产仍为上述 r17.11，用户要求迁移留到正式部署时执行。
此前生产于北京时间 2026-11-03 10:22:41 切到 `v0.2.17+r17.4`，固定提交
`684a5da965bb4e3bd688aba06778c52d03cae530`；10:31:14 完成旧连接自然收尾及插件/后台接管，
保留 Cookie Pin 0.3.20。制品、通过项及未测边界见[部署状态](deployment-state.md)。
此前 2026-10-20 的版本、价格异常观测，以及排空延后、重试与成功记录仍作为历史事实保留。
下文“未部署”“未切换”保留各阶段当时状态，本轮纳入的内容以上方当前生产及下节上线记录为准。

## 模型广场价格显示（2026-11-21）

用户授权将本地模型广场修改合入主分支并推送。本次为本地修改，合并前远端 `main` 为
`b42397b4ee753540b3522b897a55c302cf1ee9ba`，功能提交为
`00da3ff600531eff905c24a450763052b1f02e69`，直接基于该主线提交。
模型广场统一用站内美元 `$` 展示，可切换所选分组的计费基价和基价乘当前生效倍率后的价格，
移除人民币折算与官方参考价模式。实际计费、充值、迁移和插件改动不在本次范围内。
在该基线上，相关前端 9 文件 85 项测试、定向 ESLint、类型检查、生产构建及
`go test -tags=embed ./internal/web` 均通过。未运行本地全量回归或执行部署。

2026-11-21 用户确认只登记候选，生产部署另行安排。专项候选 `v0.2.23+r17.16`
在 r17.15 基础上纳入 OpenAI 降智管理员路由 `f49ef7340` 和上述模型广场价格显示。
标签 `deployment-candidate/r17.16` 固定于 `25792a26aceada81bcdd5553bc747d4f5356efa4`，
与审核源码 `111836d0141a457c0a03a81b7d1cb39d8aeabf49` 仅差 VERSION。
本轮定向回归 23 项及[专项 CI #70](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/44785608439)
全部通过，远端登记提交为 `43fce17d738d7959af925df996f421f0d9173e4c`。
生产只读核验为蓝槽 r17.14，历史迁移按既有别名与校验和匹配。274–278 留待部署，本轮未切流。

同日用户另行授权部署。正式候选已接替 r17.14 在绿槽运行，生产迁移 274–278 已执行，
北京时间 10:05:17 最终确认旧槽待命、公网就绪及后台单活。详见[部署回执](deployment-state.md)。

## 模型广场折扣后人民币展示（2026-11-24）

按用户要求，广场切换项改为「折扣前」/「折扣后」：折扣前显示所选分组站内基价 `$`；折扣后显示
基价 ÷ 10 × 当前生效倍率，以 `¥` 展示。此为前端显示换算，不改变充值或实际扣费。Token 固定按 1M，
按次、图片和视频保留原单位；卡片、列表、详情、分组对比及排序复用同一价格口径。

验证：模型广场 5 个 Vitest 文件 66 项、前端 ESLint、`vue-tsc --noEmit` 和生产构建通过。
全量 Vitest 3575/3576 项通过，唯一失败为无关的 `PlanEditDialog.spec.ts` 货币空格断言。
线上公开目录显示 17 个分组、177 个分组报价，页面去重为 74 个模型；Claude Kiro 示例基价 `$1/1M`、
倍率 `0.7`，页面折扣后显示 `¥0.07`。未发起付费模型请求。

前端源码改动未同步到 `backend/internal/web/dist`；若从跟踪 embed 目录直接打包，需先构建前端资源。
本次净改动仅包含模型广场前端、对应测试及产品规则/实现文档；不含后端计费、迁移、部署工具或版本号变更。

## 官方 v0.2.23 本地整合（2026-11-20）

用户指定 [官方 Releases](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.23)，固定源码
`5af9afb588c4b014b3df9db7d4073af1f8ae01b6`。从上一官方基线
`dab829a4e9b7d1cc307189aea8b0319eb29e29d0` 按行为移植增量（上游涉及 524 个路径）。
本项目开始适配时为 `22f9470998923ab477e1e5478c069479ce959a32`。
本地 main 整合前为 `b68861ab503e62c7e417aa0a58c715c107088e10`，
整合纳入的远端 main 为 `cc69d661157e442b83d4ac053b5d66e9ad9c2b22`，含管理员账号近期统计修复。

- 金额按官方计算，包含模型价卡、服务档位、长上下文阶梯和 OpenAI 缓存写入计费。
  保留跨组订阅和批量图片资金来源。旧分组自定义门槛退出算价，原数据库字段及历史迁移保留。
- 纳入官方模型和协议适配、网关请求与流错误处理、账号配额、用量查询和分组汇总更新。
  Antigravity 兼容流心跳后无内容即结束或超时，向客户端发 SSE 错误并释放绑定。
  Codex 派生请求沿用父会话键时复用父会话缓存映射。
- 五份新增迁移编为 274–278，涉及按 Key 成本查询索引、缓存写入 TTL、分组 Ultrafast、
  分组用量汇总和渠道 Ultrafast 倍率。273 及之前的 SQL 逐文件与适配前提交一致。
- 后端全量 unit、隔离 PostgreSQL 17 和 Redis 上的 integration 均通过。使用合并前 273
  的 SQL 初始化另一隔离库，写入历史分组后升级至 278，再执行一次启动迁移。两轮均验证旧迁移记录、
  原分组 JSON、新列默认值和新索引有效，迁移记录只增加五条。
- 前端以 pnpm 11.21.0 冻结安装、类型检查及生产构建通过，全量 433 个测试文件、3,575 项通过。
  未以生产数据副本或真实供应商调用验收，未执行生产迁移、推送、登记候选或部署。
- 本项目结果代码提交为 `fc257e1d94e2d76b167ab85776e8676edf7ef3d8`，直接基于上述远端 main。
  整合主线后的 Ent/Wire 重生成无差异，管理员账号近期统计测试、隔离库受限管理员专项、内嵌服务构建及
  Web 测试均通过。前端全量 ESLint、后端相对该主线的 golangci-lint v2.14.0 均通过，独立重建的前端目录
  与已提交的内嵌资源逐字节一致。本次源码合并未分配发布序号。

复查后修复 Antigravity 两个边界，代码提交为 `27036dcc900e62f70aa066e75cfdba750f8e9e21`。
排队已发送心跳后，上游无内容结束或超时，Responses 和 Chat Completions 均向客户端发送 SSE 错误。
旧请求结束时由 Redis 原子比较并删除当前绑定，并发切换到另一账号时保留新绑定。
本轮定向网关和服务测试、隔离 Redis 的 GatewayCacheSuite、全后端 unit 测试编译、内嵌构建和增量 lint 均通过。
本轮未重跑全量测试或调用真实供应商。

2026-11-20 用户授权推送主分支并登记候选。只读核对 Nginx 接流端口、就绪实例标识和容器镜像，
确认当时生产为蓝槽 r17.14，完整源码 `801c64ae6f61ce828a6b2e3ca60e372ff802ae71`。
首次推送检查报告两项 Go lint 问题，修订 `a58d50d3a0bec0facaafa6608b0b0c40c07c7281`
删除无调用的成本统计辅助函数并修正格式，成本统计定向回归及 CI 同基线 lint 通过。
专项审核提交 `14099a14862ec68ee0cf885e7030a961ea935f4b` 对应的
[CI #66](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/44713843662) 全部通过，含 Nginx 长连接交接、
后端单元与集成、前端全量检查及 Linux 内嵌构建、部署脚本、lint 和安全扫描。
专项候选 `v0.2.23+r17.15` 固定于 `93ea53e2c69be09d3170a2f73d39cee0b7fa0bc1`，
相对审核源码仅变更 VERSION。登记提交 `5a8441b9ca3a4d779ada9c9a22e3bb8366c426ba` 已核对。
本轮止于候选登记，未执行生产迁移或切流。

## 客户长上下文加价统一由分组控制（2026-11-18 的历史选择，后由 v0.2.23 修订）

用户明确撤回账号覆盖分组的售价规则，要求只保留分组控制。基于已合并官方适配的 main
`8a37f55014323e4865761acc701a063a686520f8` 创建独立 `codex/group-long-context-billing` 工作区；初次实现时未提交、未推送、未部署。
生产调查确认 r17.11 `cc4c907e1c264403e870d52367316399788fe4e1` 的 #86 分组及鉴权缓存均为
开启、272000；账单 #19901846 输入含缓存 388359 tokens，由账号 false 阻止加价。
旧前端在所选分组均开启时隐藏账号开关，后端仍读取账号旧值，形成不可见的售价覆盖。

本次移除客户计费入口的账号开关及传参、账号创建/编辑/批量编辑控件和隐藏辅助函数。
统一由实际分组解析长上下文定价，保留精确模型自定义阈值、缓存计量、倍率、渠道区间和模型订阅豁免；
无渠道解析器时仍使用分组策略。历史账号字段仅继续用于原上游成本统计，不改存量数据或迁移。
下文官方整合中的“账号覆盖分组”保留当时事实，当前产品规则以本节及规则文档为准。
本次验证通过：backend service 完整 unit；关键客户扣费与独立成本场景 race；后端 `go build ./...`；
前端账号表单、分组门槛及国际化共 37 文件 700 项，TypeScript 检查、相关 ESLint 与生产构建。
新增真实用量回归覆盖 108 组组合（分组开关、账号旧值、默认/自定义/模型门槛、边界和无解析器），
逐项核对实际扣费、账单标记和上游成本。生产构建输出在临时目录，未改写已跟踪的嵌入制品。
未重跑独立数据库集成、真实浏览器交互或完整仓库套件；未重算历史账单、调用收费供应商或部署。

2026-11-19 用户授权修复审查中的三项问题：通用 token 入口在有分组、无解析器时也进入统一计费，
删除账号批量编辑不可达的继承提示及对应中英文文案，移除仅剩测试调用的旧计费包装函数。
新增六项无解析器回归覆盖分组关闭、272K 默认边界、自定义门槛及模型覆盖；修复前确实复现
分组关闭仍加价、自定义 128K 未生效，修复后全部通过。相关后端 174 个测试函数
（含子测试共 815 个通过事件）、前端 11 文件 101 项、类型检查、定向 ESLint 和差异格式检查通过。
该轮未重跑完整套件或生产构建，当时仍未提交、推送、迁移或部署。

2026-11-19 用户明确授权合入主分支。合并前已 fetch，远端与本地 main 均为
`8a37f55014323e4865761acc701a063a686520f8`；固定来源为 `codex/group-long-context-billing`
提交 `d360411d1737d10ec24322601a43ff2bcd739f12`，以 `--ff-only` 无冲突合入 main，
合并后代码提交即为该来源提交。主分支工作区复跑无解析器六项及真实扣费 108 组回归通过；
合并树与来源完全一致，迁移、依赖、嵌入资源和部署审核均无变化。此合并不解除官方 v0.2.20
既有安全发布阻断，未部署、未执行迁移、未重算历史账单；完整套件及远端 CI 未在此次合并核验中重跑。

## 采集筛选与历史档案宿主补齐（2026-11-19，未部署）

用户要求补齐 `archive.groups` / `archive.models`、停用后的历史读取和新记录筛选元信息，
随后授权四项审查修复并要求合入 main。合并前 fetch 确认本地与远端 main 均为
`b8a859e8d2364cf97512d5e3956567bc5180ebb1`；原始混合工作区基线为
`56dc80bd40322651706d491535fe397c258e7f93`。在固定 main 上建立独立
`codex/capture-host-support-merge` 工作区，逐路径提取本轮代码、测试和文档，未合并原整合分支。
保留主线已修复的 SSE 错误处理、测试清理断言和新计费规则；不改原混合工作区、迁移、
依赖锁、版本号、嵌入制品、部署审核或插件仓库。

本轮实现：Bridge 复用管理员分组/模型候选接口并校验能力、平台、分组 ID 和会话；
捕获实际路由分组与客户原始模型；停用后独立读取档案且状态返回未运行。
配置保存失败且回滚失败时停止采集，协调器从已保存配置恢复；启用采集时在管理锁外
等待已有历史下载结束；移除空清理回调，下载复用 `file-saver`。
真实签名包为 `sub-data-save 0.1.3` darwin-arm64，SHA-256
`3e5048748aa867e28e6df9a52bf6461a7fb8503c6ba5c7e19f5ec7b02f9e8946`。

原工作区修复后已完成真实 Chrome、Vue/签名 iframe、隔离 PostgreSQL 与本地上游联调：
加载分组、选模型、保存、匹配的 JSON/SSE 留存、页面统计和下载；分组/模型不匹配不留存，
停用后下载内容一致、新匹配调用不留存且状态未运行。该轮记录从 19 增至 21，未见页面或 API 错误。
这些是原工作区证据，不代替下面在更新后的主线基线重新执行的合并验证。

固定主线回归通过：`go test -race ./internal/service -run 'TestCapture|TestPlugin' -count=1`
（使用上述签名包）；`go test -tags=unit ./internal/service -count=1`；新增配置回滚、停用状态和
签名插件真实进程定向回归；前端插件页及三项 locale 测试共 32 项；`vue-tsc --noEmit`、
4 个改动前端文件 ESLint、Vite 生产构建（输出到 `/tmp`）和 `go build ./...` 均通过。
golangci-lint v2.14.0 使用 CI 相同的固定基线检查为 0 issues；差异格式检查通过。
本次在固定主线未重跑完整浏览器/数据库套件、全仓库 CI 或真实生产调用；上面的浏览器端到端结果
来自原混合工作区，主线额外由真实签名进程集成回归覆盖筛选、元信息、停用读取、下载及重启恢复。
未执行数据库迁移或部署，安全发布阻断仍保留，远端 main 未推送。

宿主变更提交 `c884b5967a08f94c5cdfab37970d3fc089b5c9d4` 从
`codex/capture-host-support-merge` 快进合入本地 `main`。合入后主线仍未部署，
远端仍是 `b8a859e8d2364cf97512d5e3956567bc5180ebb1`；全量验收限制如上。

### 主分支追加推送与 CI 核验（2026-11-19）

用户随后要求将本地新提交推送远端，运行测试和 CI/CD 并判断上线条件。本次将上述宿主提交及
合并记录推送到 `origin/main`，远端完整 SHA 已核对为
`e75501e2e01997460735e5ad44df3f824eddf9c1`；包含此前已推送的分组长上下文计费修复。
[本次 CI 44349772807](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/44349772807)
固定测试该 SHA，现已结束。前端完整检查/构建/内嵌资源/Linux 构建、Go lint、后端安全扫描、
后端单元、真实 Nginx SSE/WebSocket 交接和集成测试全部通过。
远端 `shell` 在排队 15 分钟后取消，未执行任何步骤；GitHub check annotations 明确报告
`The job was not acquired by Runner of type hosted even after multiple attempts`，并提示 macOS
arm64 容量限制。本地 macOS 使用 Python 3.12.14 按相同工作流补跑：Apple 容器脚本语法和
生命周期 fixture、Compose 安全/Gateway 环境/运行资源、Caddy 策略、173 项部署控制器测试和
21 项候选工具测试全部通过。此结果不冒充远端 job 成功，也不执行真实生产部署。

前端安全任务在 `Check audit exceptions` 失败。本地同一锁文件、Node 24 / pnpm 11.21.0
复现完整审计 1 high / 0 critical，仅为 `picomatch` 的 `GHSA-fc5q-39xc-vjpf`；
生产前端依赖审计为零。npm 仍提示修复版本 `>=4.0.8`，registry 最新仍为 4.0.7，4.0.8 未发布。
本轮追加核对发现 GitHub 已于 `2026-11-18T15:38:56Z` 撤回该公告；上游维护者认为允许不可信
输入提供此类 glob 并非库漏洞。GitHub 撤回状态和 npm 审计结果目前不一致，不能继续将其表述为
已确认仍有效的高危公告，也不能把现有失败门槛记成通过。公告见
[GHSA-fc5q-39xc-vjpf](https://github.com/advisories/GHSA-fc5q-39xc-vjpf)。
未新增豁免、修改审计逻辑或伪造修复版本。扫描原始回执在本机
`/tmp/sub2api-current-audit.json`、`/tmp/sub2api-current-audit-prod.json`、
`/tmp/sub2api-new-advisory.json`；远端任务状态保存在 `/tmp/sub2api-current-ci-jobs.json`。

本次流水线未全绿：前端安全失败、远端部署工具 job 取消、候选登记 skipped。
当前不能上线：安全任务失败，且 `.github/deployment-review.json` 仍为旧版 r17.11 的专项审核，
不能批准本次源码；未登记本次候选，也未执行最终镜像、迁移、插件与回退专项验收或新生产备份。
真实签名采集插件用例需要 `SUB2API_TEST_CAPTURE_PACKAGE`，当前 CI 未提供该变量，会跳过该项；
上节的本地签名进程证据不冒充本次 CI 或生产目标镜像验证。未更改生产或执行迁移。

### 发布准备修复（2026-11-19，未切流）

用户要求修复未通过项并完成发布准备。源码固定到 `6320c8b646b9e1cac9d89f6036007f6de3af5209`：
安全检查仅对实时从 GitHub 核实编号、包名和撤回时间的公告排除，查询失败仍阻断；未新增豁免。
macOS job 使用 Intel runner；首轮修复 CI 44358551565 的前端安全及 macOS job 均已通过。
部署构建白名单追加六条 268–273 的固定 SQL 摘要，保留历史 SQL 不变约束和完整差异/摘要审核；
隔离验收允许一个启用插件加稳定停用安装，仍验证全部插件契约，不自行启用停用插件。
本地部署工具 175 项、候选/审计工具 23 项通过；最终源码完整 CI 和候选登记仍在进行。

生产只读复核仍为 r17.11 `cc4c907e1c264403e870d52367316399788fe4e1`，迁移账本 337 条，
历史 SQL 校验一致，仅 268–273 缺失；当前快照待变更 Gemini 系分组 2 个、历史 OpenAI API Key false 账号 164 个。
Cookie Pin 0.3.20 启用；采集插件 0.1.3 已由其他操作安装、当前停用，纠正早期“未安装”快照；本轮保持状态。
后续 CI 44359483496 在支付配置测试发现异步 store 加载晚于环境销毁；仅修复测试的 store mock、动态导入等待和卸载，并补错误提示断言，不改支付业务代码。
修复提交 `8a664cfb386a4d555832c08ccc0e315ae41ee280` 为新的审核源，完整前端 430 文件/3516 项、类型及定向 lint 通过；旧来源 CI 结果不冒充新来源通过。
私有准备目录 `/opt/sub2api-control/preparations/official-v020-6320c8b64` 保存当前预检与备份；
尚未执行生产迁移，构建工具 Go 1.27.4 新摘要已查明，正式切换与插件启用不在本轮动作内。
后续完整备份恢复和六条迁移演练通过，原始角色/授权、历史账本及非目标数据一致，隔离资源已清理；完整回执与未完成发布项见部署状态的本轮准备记录。
最新主分支 CI 44363341217（main `6209dbbfc78d23fb5c8ca5f1972ccf8b9eba8f0a`）全部必需检查成功，
包括后端单元/集成、真实 Nginx 交接、前端测试/构建/Linux 编译、lint、部署工具与安全扫描。
候选登记为 skipped，尚待手动专项发布；本次成功不替代最终候选 CI、镜像隔离验收或生产准备。
随后用户完成 GitHub 登录并明确将生产迁移留到部署时；手动专项 CI 44440300284 全部成功并登记
`v0.2.20+r17.12`，固定源码 `b20457721a24006f3b2144bab479a3cbf2a6cffd`（父提交为已审查的
`8a664cfb386a4d555832c08ccc0e315ae41ee280`，仅 VERSION 不同），清单提交
`d0e084894dc96dab59611c6c72fde85dedbbd7cb`。2026-11-19 10:32:11 最终镜像及原签名插件、迁移、
交接/回退隔离验收全部通过；10:34:32 复核生产身份、迁移、配置和插件未变，临时资源清理通过。
本轮准备阶段验证完成，尚未生产迁移、安装控制器工具、生成正式 PREPARED 或切流。
制品摘要、私有回执和部署当天的新备份/迁移入口见部署状态，不复用已过期备份。

## 采集插件接入（2026-11-11）

用户确认最小的“上传签名包、启用即可使用”流程，随后授权验证通过后合并主分支并推送宿主和插件仓库。
初次在 `56dc80bd40322651706d491535fe397c258e7f93` 的整合工作树完成实现；合并前从最新远程
`bf1cace6099defc73b907295b9c01b876a6390b0` 建立独立 `codex/capture-plugin` 分支，仅提取采集相关改动。
未纳入另一任务尚未完成的官方 v0.2.20 整合，不修改其工作树，不迁移数据库，不部署生产。
保留远程已合入的共享订阅额度、分组长上下文阈值和依赖安全修复。源码 VERSION 保留主分支值，
不以另一工作区的 `0.2.20+r17.6` 冒充已发布身份。

实际采用：通用 `data.capture.v1` 协议、独立采集运行时和有界异步队列；Claude/OpenAI 普通
HTTP 的 JSON/SSE 原始上游正文；管理员列表/下载与 UI Bridge；默认持久化目录；限定
`jzg-lab.sub-data-save` 的内置发布者公钥。保留原有 Cookie Pin 出站槽位、签名要求与未测试版本
确认流程。不采集探针、失败/断流/取消调用、WebSocket、独立媒体接口及异步任务。
插件仓库 `sub-data-save` 构建了 0.1.1 的 darwin-arm64 和 linux-amd64 签名候选包，私钥存放在仓库外。

本轮通过：插件 `go test -race ./...`；宿主携带真实本机签名包的
`go test -race ./internal/service -run 'TestCapture|TestPlugin' -count=1`；插件页 16 项测试、
类型检查、定向 ESLint、前端生产构建；清单 schema 与 HTML Bridge 自检；内嵌程序构建及 web embed 测试。
真实进程验证空配置启用、保存、列表、下载、路径穿越拒绝、重新启用后保留数据；仓储和已有出站槽位
使用隔离 fixture。公共转发入口使用假上游覆盖 Claude/OpenAI 的 JSON/SSE、协议转换及直通路径。
独立分支仅重新生成采集注入对应的 Wire 代码，未携带整合工作区的其他 Wire 修复。
采集所需的 `httputil/body_budget.go` 与独立额度生命周期测试一并纳入；不带入尚未完成的通用入口解码改动。

未测：真实收费供应商、生产 Cookie Pin 二进制联调、数据库集成、生产部署、跨容器持久化与压力测试。
全量后端/官方整合验收不属于本次专项通过结论；初测在整合工作区，合并前在最新主分支上独立重测。队列、内存、磁盘额度耗尽或停机可能漏存，模型响应不等待归档确认。
旧宿主仍须升级本次通用能力；本地候选包不是可直接交给旧生产宿主的免升级补丁。

本次合并与推送结果：宿主功能提交 `a8a75bced21c32d39150fe60a0fcebc9b39e7de7`
从 `codex/capture-plugin` 快进合入 `main`，已推送并由 `git ls-remote` 核验远程同 SHA。
插件实现提交 `946018a555dbd5d607a22c88271c132933f9fb59` 已推送至 `sub-data-save/main`，
远程完整 SHA 核验一致；未提交私钥、真实采集数据或二进制包。
最终独立主分支重测：真实签名插件与全部 `TestCapture|TestPlugin` race、额度工具 race、
插件全部 race、前端 16 项/定向 lint/含类型检查的构建、内嵌 Go 构建及 web 测试均通过。
Linux amd64 签名候选包 SHA-256：`30aa67ad15bf71d469c50749150a201404b96c3df826b1f737f1ef9c0974e88d`。
远程全量 CI 结果未在本轮核验，不等于候选发布或生产验收通过；未变更部署审核、候选清单或生产环境。

本轮 CI 更正：首次远程运行 `42885767477` 的 Go lint 失败，报告采集 SSE 的两处
`strings.Builder` 写入和真实插件测试的文件关闭/目录清理共 4 处未处理返回值。
前端、Shell 与安全扫描已通过；不能把最初专项测试通过解释为整个 CI 通过。
已显式处理 Builder 的恒为 nil 返回值，并对测试清理结果作断言，未关闭检查或更改 lint 基线。
修复后本地重跑带真实签名包的 `TestCapture|TestPlugin` race 通过；使用 CI 相同的
`golangci-lint v2.14.0` 与 `--new-from-rev=669ec02c6d720d86e3afe6a97a750dad776fad84`
完整检查报告 `0 issues`。新一轮远程 CI 结果完成后追加；本次不部署。

CI 修复结果：提交 `2bfc6f1cbc58263760144b3a5c255ada75e520ad` 已推送 main。
北京时间 2026-11-11 04:05 后核验 [CI 42888922496](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/42888922496)
整体 `Success`，耗时 17 分 10 秒；Go lint、后端全量单元/集成测试、真实 Nginx SSE/WebSocket 切换、
前端 lint/类型/全量测试/构建、内嵌资源及 Linux 编译、Shell 与前后端安全扫描全部通过。
候选登记按现有审核门槛跳过，没有生成本次部署候选或执行生产切换；通知与运行环境迁移提示不是检查失败。

### 本次专项部署准备（2026-11-11）

用户已明确授权将当前 main 全部上线，包含共享订阅、长上下文配置、必要迁移 266/267 和专项工具适配。
现场只读核验：绿槽 r17.9 `bf4fba6e30501fefc64dbc3e317a59ab90915883` 正在接流量，入口 ready，
蓝槽保留 r17.8；无 retiring/core_only/待恢复服务，原 PostgreSQL/Redis 运行正常；266/267 字段与账本尚不存在。
已扩展维护构建的精确文件白名单与固定 SQL 摘要校验；多项新增迁移一起验证旧结构到新结构及旧版返回，
历史账本不得变化。新增账务上线后禁止无条件按钮回退，避免旧 worker 接管未结案订阅任务。
本地部署工具 170 项测试通过；后续新候选 CI、最终镜像隔离验收、生产备份/迁移/切换证据完成后追加。

上线结果补充：工具提交 `99c48902f2224dca24131608b60ac566faa688f9`、审核提交
`bf1ac09f05aec782f7c5c0b5f9d18f4542eb037c` 已推送；用户显式触发的专项 CI `42923289662`
全部通过并登记 `r17.11`，冻结源码 `cc4c907e1c264403e870d52367316399788fe4e1` 仅改 VERSION。
生产备份及独立镜像验收后，266/267 以事务执行，335 条账本增至 337，历史 checksum 不变。
跨构建依赖缓存缺失修复为 `f6a9aff1b09263a897c9d09a997fc00c2725e20c`，保留离线测试；
首次切流因公网 DNS 超时恢复 r17.9，第二次准备同样失败。旧连接自然结束后，最小 DNS 一次重试
修复 `770d546eb5cc52ab02c6523151e1eb7d234e3537` 完成 173 项部署测试并推送安装；
不重试 HTTP/TLS 错误，不修改 DNS 配置，不改历史失败任务状态。
最终任务 `job-897cbfcd3c9b4b698bf53e74d83439ca` 重新构建/验收/备份后切到 r17.11，`ACCEPTED`，
共享订阅、长上下文门槛和采集宿主支持已上线，原 Cookie Pin 保留；采集插件包未在生产安装/启用。
绿槽旧请求已自然收尾，绿槽 standby、请求为 0、无 retiring 或待恢复标记；
完整镜像、备份、工具和回执见[部署状态](deployment-state.md)。
外部采样有一次无响应超时，不宣称绝对无感；未做收费模型调用或压力测试。缓存修复提交的后续
CI `42925934862` 集成步骤失败（详情需 GitHub 登录，根因未查明），不能写成全绿；固定候选完整 CI
和最终镜像隔离验收均通过。DNS 修复提交的后续完整 CI `42930154361` 随后全部成功，
包含数据库集成测试，保留前轮失败记录及根因未查明的边界。

## 按 Key 选择扣费来源与老平台订阅迁移（2026-11-29，本地主线）

用户确认后将订阅修复合入本地 `main`。合并前为 `7a0a1311b79b34d95035f08f44e4269a0aebcca0`，合并结果为 `795039ceaec5ed14cb5f6de3d583e15b4b3893d1`。该提交第一父节点为原主线，第二父节点为下面的兼容版本，含单独检出并重建的内嵌前端。单独保留工作区里待处理的采集插件改动。过渡版本从 r17.17 的实际提交 `c83b2baca355145368314ac031cf2dd9a4cb7880` 单独制作，本地分支 `codex/subscription-billing-bridge`，提交 `aaa3cf925b43ac87a8680bf0cbc00088a60b664d`。本轮没有上游合并、推送或生产部署。

在独立 PostgreSQL 库运行两个版本的进程并实际执行迁移。起始钱包 20、订阅已用 2。兼容版在迁移前花 1 后为 20/3；迁移后钱包花 2 后为 18/3，正式版重放同一请求仍为 18/3。订阅花 7 达到日限 10 后，退回兼容版订阅请求被拒，钱包仍可花 3，再回正式版花 1，最终为 14/10。数据库回归覆盖迟到付款、重复履约、到期前后续购、同日重置后的图片结算与退款。扩大的回归曾因锁测试的列数与列表测试夹具互相干扰而失败，修正后通过。两个后端版本均编译，正式前端类型检查、相关组件回归和生产构建通过。此处未演练生产 Nginx/镜像和真实支付通道。[两阶段上线前检查](merge-deploy-guide.md#从-r1717-升级到按-key-选择订阅额度)

合并验证在独立检出中执行。前端 435 个文件、3,598 项测试通过，类型检查、改动文件 ESLint、前端生产构建、内嵌资源测试和 Linux amd64 服务编译均通过。迁移与扣费在两个进程共用同一临时 PostgreSQL 数据库重测通过；全量仓储集成在独立 PostgreSQL 库与本机 Valkey 进程上通过。部署脚本的 177 项测试通过。

首次扩大检查时，外部依赖目录的软链接导致一项前端测试装载失败，缓存模拟器未推进 TTL 导致两项仓储测试超时，跨版本检查脚本的临时路径别名导致 Go 未加载测试入口。更正隔离环境后分别整组复验通过。全量 Go unit 有两项在原主线也能稳定复现的失败：网关白名单挂载顺序的源码断言，以及旧采集用例期望一次记录、实际得到两次。另有一次邮件队列并发停止测试失败；在候选和基线各独立重跑 50 次均通过。排除上述两项稳定复现的旧断言后，候选的 service 与 routes 两包整包复验通过。

### 2026-11-30 四项更新 CI 核验

- Rawdata v2 采集热修固定提交 `08022263b39829835270450488089f7dd29f24da` 完整 CI 通过。
  [采集热修 CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/46269083799)
- 渠道实时状态与密钥分组固定提交 `a5ed7a61d5f75bbd5cf5b6acbd1b14d82535b222` 完整 CI 通过。
  网关白名单顺序断言随已注册的中间件签名更新，隔离 PostgreSQL 的渠道空闲探测通过。
  [渠道 CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/46283340863)
- 每日签到与充值盲盒固定提交 `fdb2797c0bbffe2f7b38af1b5bb938e4e270eadf` 完整 CI 通过。
  隔离 PostgreSQL 的签到、盲盒与抽奖分布通过。
  [签到 CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/46283384516)
- 订阅兼容版先修正查询清理的 lint，再补齐 API 合约中新增的 `billing_source`。
  最终过渡版 `766ab2775a3d8d58c6cb361f646b86136e490121` 完整 CI 通过，未改写迁移。
  [订阅过渡版 CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/46285840751)
- 包含四项更新的主线 `b5c0b49671d0675d0a49a032ac614714c881703c` 完整 CI 通过，包含真实 Nginx
  的 SSE/WebSocket 交接和集成测试。其前一验证提交通过隔离 PostgreSQL 与 Valkey 的全量仓储集成
  （906 个通过的顶层测试），最终提交仅更新过渡版 SHA 约束和指南。最终两份固定源码重新执行隔离
  双进程扣费演练，迁移前旧扣费、迁移后钱包与订阅各自扣费、重放不重复收费及退回兼容版均通过。
  [合并主线 CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/46286309911)

本轮只完成源码推送及验证。候选登记审核仍指向旧版本，未分配新发布序号，未准备或切换生产。

## 全站通用订阅额度（已随 r17.11 部署）

本轮从 `0a73f9b6bb82fc9800aba87d7e6eb63ff4f3aecb` 开始，无上游合并。按用户确认，订阅额度跨
可访问分组共用，按请求目标分组单价计费；既有日/周/月额度、刷新和到期/续期规则不变。
已有订阅保留原有额度、使用量及刷新锚点，不重置、不折算、不合并；并存时优先使用最早到期
且仍可用的一份。有效订阅耗尽后不回退钱包，无有效订阅时保留原余额计费，分组访问限制不变。

普通异步图片与批量图片同样使用订阅额度。批量提交预占完整金额并固定来源订阅、目标分组和
预占时的日/周/月窗口；结算/退款只修正仍匹配的旧窗口，不给新周期增加额度。新任务跨进程
热交接时暂停提交，避免旧后台将订阅任务误按钱包结算；已预占任务仍可完成结算。迁移
`266_batch_image_subscription_billing.sql` 仅为新增批量结算快照/状态列；旧后台不可处理
尚未终结的订阅批量任务。具体排空和回退前置检查见[合并与部署更新指南](merge-deploy-guide.md)。

验证：前端类型检查、定向 ESLint、47 项相关测试和生产构建通过；PostgreSQL 集成回归覆盖
预占、结算、退款、窗口刷新、并发和回退前置检查并通过；修正测试夹具后，定向 service、
handler、middleware 回归通过，内嵌资源测试和带 embed 的服务器编译通过。全量 service、handler、
middleware、repository unit 中后三包通过；service 包存在基线也复现的 Unix 可执行文件/插件
文件测试失败及其他既有失败，不将全量结果记为通过。实现已提交为
`bbf3634a`（`codex/shared-subscription-quota`）。早期远端 fetch/push 遇到连接重置，之后成功
读取 `origin/main` 为 `0a73f9b6`。复查未发现阻断问题，本地 `main` 已快进合入功能及审查记录；
此前 HTTPS 推送超时，SSH 推送因无可用公钥认证失败；当时远端结果未能核实。用户于
2026-11-09 明确要求与分组阈值功能一并合并推送，合并提交及最终远端核验见下节。
没有执行迁移、部署或生产切换。

## 分组长上下文计费阈值（2026-11-09 合并，已随 r17.11 部署）

工作区起点为 `0a73f9b6bb82fc9800aba87d7e6eb63ff4f3aecb`，本地功能提交为
`761939f3`（`feat(groups): configure long-context billing thresholds`），分支
`codex/group-long-context-threshold`；未合并上游。保留既有开关和模型费率/账号豁免，仅新增分组
默认阈值与精确计费模型覆盖，1K 为 1,000 tokens。空配置沿用原模型门槛；不具有原长上下文附加费的
模型不增加费用；存在显式渠道区间时继续由区间定价优先。阈值字段存于新增迁移
`267_group_long_context_pricing.sql`，API Key 鉴权快照更新为版本 25。

行为对照：相同 129,000 输入、1,000 输出，模型原门槛 200,000、倍率 2/1.5、分组门槛 128,000，
基线输出输入费 0.387、输出费 0.015、未触发；修改后输入费 0.774、输出费 0.0225、触发。
模型倍率及共享价格目录保持不变。前端中英文表单测试、GroupsView 实际表单测试、模型广场/账号计费回归
共 8 文件 76 项通过；定向 ESLint、vue-tsc、Vite 生产构建通过。桌面、390px 手机和深色界面浏览器
核对了分组值和模型覆盖的加载/编辑，未发生横向溢出。PostgreSQL/Redis 隔离服务中分组写读/清空、
鉴权投影和 GroupRepo/APIKeyRepo 回归通过。Go service 全包、管理员/DTO/handler/server/migrations
测试通过；repository 全包另有 `TestInflightReservation_RenewalKeepsStreamingReservationAlive`
单项失败，基线同一测试也复现同一租约断言失败，跳过该基线失败项后的其余 repository 测试通过。
最后的定向计费、管理 handler、web embed 测试及 `-tags=embed` 服务端构建通过。

初次 fetch 和两次 push 遇连接超时/重置；连接恢复后以普通非强制推送成功上传，
`git ls-remote` 核对 `origin/codex/group-long-context-threshold` 固定为
`f45c2d686a4389548f5f996cec26f6b458100aa5`。随后成功 fetch 并核实 `origin/main` 仍为起点
`0a73f9b6bb82fc9800aba87d7e6eb63ff4f3aecb`，没有需要合并的新主线提交。本轮没有部署或运行生产迁移；正式回退保留新增迁移、
本产品规则和历史记录，不通过恢复数据库来回退应用代码。

同日用户要求修复审查发现的问题，结果提交为 `6510e8b674eedc76d848ca953b5e532da0a71d53`，
沿用上述功能分支。分组复制为模型定价的价格指针和区间价格指针创建独立副本，保留其它
`ChannelModelPricing.Clone()` 调用的只读约定；补齐完整复制流程、持久化前拷贝及关闭状态回归。
Ent schema 与生成代码统一为非空、默认 `{}`，包含 PostgreSQL 默认表达式；修复时未改当时的迁移内容，合并时将分组阈值迁移顺延至 267，保留订阅批量计费的迁移 266。
以 `f25970923f7aad1c95dc4850706624cf6053621b` 的原复制调用和 schema 叠加新回归作对照，
分别复现共享价格指针与可空字段断言失败；为测试替身附加的深拷贝 helper 不参与基线的复制调用。
修复后在 Docker Go 1.27.3、`GOMAXPROCS=2`、`go test -p 1` 环境下，service、管理 handler 和
Ent schema 的 20 个顶层测试、含子测试共 48 项通过；格式与差异检查通过。补丁在独立文件副本上
执行回退并逐文件比对原内容通过。首次共享目录生成失败和容器并发编译资源中断均已修正后重验。

用户随后明确要求将最近两项功能一并合并推送。本地 `main` 原含共享订阅额度功能提交
`bbf3634a` 及其记录；现与分组阈值分支合为本地提交 `132b54be`。订阅批量计费迁移 266 保持不动，
分组阈值迁移顺延为 `267_group_long_context_pricing.sql`。合并后前端生产构建及两功能相关的
5 个测试文件、45 项通过；Go 未能在合并树上重跑，本机没有 Go 且 Docker daemon 未启动；
此前两分支各自的定向 Go 测试记录如上。普通推送成功；远端 `refs/heads/main` 经 `git ls-remote`
核实为 `c76b9d012cd5a42c121d86d6f189de3e15214715`，含两项功能及合并状态记录。未执行数据库迁移或部署。

同日用户要求修复合并后的 CI 失败，本轮基线为 `031c43e1c124d6addb3c19cc884efc92698eb9f0`。
已核对 GitHub CI `42623177891`、`42623707434` 的原始日志，定位三处阻断并修正：

- 分组 JSON 默认值中的 PostgreSQL `::jsonb` 被用于 SQLite，导致大量单测在建表阶段失败。
  改用方言默认表达式并通过 `go generate ./ent` 重生成；PostgreSQL 默认值和 NOT NULL 保留，
  历史迁移 266/267 未修改。新增实际 SQLite 建表/写入回归，在原基线上先复现同一语法错误，
  修复后通过，并继续断言生成 schema 的 PostgreSQL 契约。
- 批量订阅结算状态变量初始化被所有分支覆盖，触发新增增量 lint；移除无效初始赋值，状态转换不变。
- govulncheck 命中可达漏洞 `GO-2026-6888`、`GO-2026-6865`。仅将 brotli 升至首个修复版本
  1.2.7、compress 升至 1.20.2，保留 Go 1.27.3 和安全门槛；压缩兼容定向回归通过，
  govulncheck 报告 0 个影响当前代码的漏洞（另有 6 个仅存在于未调用模块路径的通告）。

本地隔离 Linux 检查：SQLite/字段契约和压缩回归通过；全量 unit 的 service 及其余包通过，
repository 的既有过期/续租计时测试出现失败，定向重复运行续租测试有通过也有失败；
此前功能验证已记录基线同类失败，本轮不跳过测试、不调整业务 TTL。本地全量结果仍记为失败；
后续远端全量结果见下文，两者分别记录。

修复提交 `4a8befb5ea37defc6ed109a605e264006eda7d4b` 已普通推送至 `origin/main`，远端完整 SHA
核验一致。本地模块校验和 Linux embed 编译通过；lint 在本地并发编译时被内存限制终止（137），
不记为本地通过。GitHub [CI 42631587031](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/42631587031)
已通过全量 unit、真实 Nginx SSE/WS 切流 race、前端完整检查/编译/内嵌构建、同版固定基线增量 lint、
双端安全及部署工具检查；最终数据库集成失败，原始日志确认是新增批量订阅夹具遗留分组，
导致后续 `TestGroupRepoSuite/TestList` 的第一页已满及 `TestListActiveByPlatform` 数量断言失败。
补充 `batchSubscriptionFixture` 的按 ID 清理：删除本夹具任务、账务去重记录和用户（级联密钥/订阅），
再删除来源/目标分组；不改业务查询、计费、分页或测试预期。隔离数据库先复现同样两项失败，
修复后本地 repository 整包在 PostgreSQL 14 上仍有既有续租计时失败及执行计划索引选择断言失败，
未记为整包通过；批量订阅和分组用例定向连跑通过（6.865 秒）。夹具修复提交
`1a5de1dd0d4894a3a40e69d5b44e80291aa88999` 已普通推送，随后 fetch 核对 `origin/main` 与本地
完整 SHA 一致。该固定源码的 GitHub [CI 42636413731](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/42636413731)
于 2026-11-09 完整通过：全量 unit、真实 Nginx SSE/WS 切流 race、PostgreSQL 18/Redis 8
数据库集成、前端全量检查/构建及后端 embed 编译、增量 lint、双端安全和部署工具检查均成功。
`Register candidate (never deploy)` 为 skipped，测试通过不代表新候选已登记或生产已切换。
本轮证据保存在 `D:\WorkSpace\sub2api-ci-fix-evidence`，包括哈希固定的原/新源码归档、补丁、
原样日志与命令/退出码记录；最终补丁在独立副本上重建 11 个文件，并通过逐文件摘要核对，
回退脚本在另一独立副本恢复同样 11 个路径的原内容。Windows 补丁验证使用匹配归档换行的
`core.autocrlf=true`，回退直接从原归档恢复准确字节。回退仅针对源码，不代表生产账务回退。
可复用的验证/候选/部署证据分层经验已通过 Obsidian CLI 记录为“技术资产/CI 验证与发布审核分层”。

当时的候选冻结日志另有 `STALE_REVIEW: code changed after review`；审核仅覆盖旧源码。
本轮含迁移、订阅计费和依赖差异，须按专项审核；当时既有 SSH 别名未解析，未续签旧普通审核、
未手工修改版本号或创建候选，更未执行生产迁移/部署。后续重新核实与登记记录如下。

用户随后明确要求处理候选登记。2026-11-09 通过现有有效 SSH 配置只读核实生产实际为 r17.9
`bf4fba6e30501fefc64dbc3e317a59ab90915883`，并审查其到固定源码
`9d81be7c702ca91f5ebd279b818b1bc720f58a74` 的完整差异。共享额度、分组长上下文门槛和 CI
修复均在范围内；只新增迁移 266/267 及 266 回退前置检查，不改历史迁移。335 条生产迁移账本中，
目标源码 314 条既有迁移按实际算法及别名全部匹配，仅 266/267 待执行。现行审核改为专项，数据与
依赖为 reviewed_change，配置/插件不变，回退为 conditional；审批由 Codex 按本次用户授权实际
完成候选审查，不冒充用户亲自审源码。已通过的当前 main CI 为
[42639763520](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/42639763520)，但登记 skipped。
专项审核提交 `fabb66eaf51d641fe345990c1a768277c8c488a2` 已推送；显式手动触发
`publish_special=true` 后，[CI 42646565822](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/42646565822)
于 2026-11-09 15:54 UTC 完整通过，`Register candidate (never deploy)` 为 success。
全量 unit、PostgreSQL 18/Redis 8 integration、真实 Nginx SSE/WS race、前端全量检查/构建、
embed/Linux 编译、Go lint、双端安全和部署/候选工具均通过；本地 Windows 的 21 项工具测试中
20 项通过，另 1 项导入 Linux `fcntl` 报错，远端 macOS 对应整套已通过，不将本地结果改写为通过。

流水线自动登记专项候选 **`v0.2.17+r17.10`**：固定源码
`7ed539db47aaad7545c3679e5ed444d6274083ae`，永久标签 `deployment-candidate/r17.10`，
是已审源码 `9d81be7c702ca91f5ebd279b818b1bc720f58a74` 的仅 VERSION 变化子提交。
清单追加提交 `604026810a10ded6513f9aea902cbd0f5f4fe7e1` 已核对，基线 r17.9、专项通道、
候选/输入源码和 CI 链接彼此一致。未手工修改 VERSION 或清单，原候选与标签保留。
普通 Git HTTPS 连接反复超时/重置，故通过 GitHub Git database API 上传相同 blob/tree/commit，
逐级核对完整 SHA 后非强制快进；机器人提交与标签也按原始对象摘要导入并快进本地 main，未重写提交。
2026-11-10 再核验已登记状态时，生产 SSH 在 banner exchange 超时，未取得控制器刷新回执，
故只确认 GitHub 清单已登记，不能据此声称线上页面已刷新或新程序已运行。
同日从控制器所用的公开 raw 清单网址取得 HTTP 200，并匹配 r17.10 的完整源码；
这证明发布清单可取，仍不替代生产服务器自身的网络与页面刷新验证。
本轮原件、修改归档、补丁、原样命令/输出/退出码和独立副本回退验证保存于
`D:\WorkSpace\sub2api-candidate-registration-evidence`；五个审核/文档文件的补丁重建及回退摘要一致。
生产工具当前仅支持迁移 265，
266/267 的专项工具适配、最终镜像隔离验证、生产备份/迁移/准备及上线均未执行且不在此次授权内。

## 官方 v0.2.20 整合（新主线适配完成，安全发布受阻）

本节保留最初合并与安全阻断过程；后续已修复阻断并完成 r17.12 候选及镜像验收，
当前状态见[部署状态](deployment-state.md)顶部的发布准备记录。

### 2026-11-18 新基线验收与依赖修复

2026-11-18 用户明确要求先合并主分支，保留安全发布阻断。合并前远端 main 为
`02f7aeb85a83f012288d2980a31f26718ffd46f7`，整合分支为
`e7e9bde2a37488e6e1220e210949f7ebd4c84c31`。使用保留历史的 merge，结果为
`0d3585cc50e0dcd1240dabcd80762e5110ba8b4b`；两者 Git tree 均为
`541ba665f4c45213e00e838de5fc5bb653aa85a0`，没有新增代码冲突或行为改动。
本次追加提交只更新记录；不沿用旧审核批准新候选，不豁免 picomatch，不执行生产部署。

本轮结果提交：`ad5cc1912449950cd55d0b60fb8514ca9b687e89`，已推送
`origin/codex/official-v020-release` 并核对远端完整 SHA。随后按用户明确要求合入 main，见下方记录；未登记候选或部署。
固定源码 [CI 44278975985](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/44278975985)
已完成，整体 failure：freeze、前端完整检查与构建、部署工具、后端 unit/integration、真实 Nginx
SSE/WebSocket 切换 race、Go lint、后端安全扫描均 success。唯一失败任务为
`security / frontend-security`，失败步骤为 `Check audit exceptions`；候选登记 skipped。
公开 API 已核对固定源码和各任务最终结果；远端详细日志需要登录，未取得，本地同源码审计与审核脚本
复现唯一剩余的 picomatch high 阻断（见下文），不将本地日志冒充远端日志。
没有修改既有部署审核、候选清单、生产数据库或插件。北京时间约 17:58 只读核验蓝槽 r17.11
仍接流量且 ready，具体身份见[部署记录](deployment-state.md#官方-v020-发布阻断与只读核验2026-11-18)。
本轮最终记录提交仅改文档；代码验收身份仍为上述 SHA，未重跑或掩盖该失败 CI。

最终本地验收：Go unit 64 个测试包通过（14000 顶层通过、109 跳过）；integration 60 个测试包通过（8563 顶层通过、86 跳过）；真实 Nginx SSE/WebSocket 切换/回切 race
通过（包含旧连接维持 31 秒），Go 同版固定历史基线 lint 为 0 新问题。未将缺 Nginx 或 Docker 的跳过计作通过。
全部已执行历史 SQL 与主线原始字节比较一致，Ent/Wire 依据合并后 schema/provider 重新生成。
提交前还恢复本地 `.gitignore` 的嵌入资源、构建源码、测试及维护文档规则，避免丢掉新哈希资源。
本机原始验收日志及 manifest 已归档至独立工作树的
`.codex-validation/official-v020-release/local-evidence.tar.gz`（忽略文件，未上传 Git），SHA-256
`7acb5476380ffc34ad834a3ce276e3113aa2e1c1827d9054bbcb77b919b2cb8c`。

工作分支 `codex/official-v020-release` 基于 main `02f7aeb85a83f012288d2980a31f26718ffd46f7`，
官方来源仍固定 `dab829a4e9b7d1cc307189aea8b0319eb29e29d0`，没有追随官方最新 main。
原工作树保持原样；与主线的 18 处文本冲突已逐项适配，另外修复自动合并遗漏的重复方法和 TLS 测试夹具。
共享订阅、分组长上下文阈值、已上线采集宿主及 266/267 的原始 SQL 均保留；六项未发布迁移改为 268–273。
账号显式长上下文开关完全覆盖分组，缺省继承；WebSocket 每轮用固定的当轮订阅重新检查准入并结算。
认证缓存版本 28 同时携带分组阈值及官方隐私限制；401 凭据重试经过原 TLS/插件/采集路径，
新增成功重试只归档最终成功响应、不保存凭据的回归。独立采集筛选/停用读取任务未混入本轮。

前端升级 Vite 7.3.8、Vitest/coverage 4.1.12、Vue 插件 6.0.11；保留 pnpm 11.21.0、SheetJS CDN 0.20.3。
Vitest 覆盖率配置按新版迁移；Blob 测试模拟改为可构造函数；源码保持 ES2020 的数组索引兼容。
已通过 Node 24 + pnpm 11.21.0 冻结安装、全量 431 文件/3520 测试、lint、类型及生产构建、内嵌资源测试，
Go 1.27.4 的本机及 Linux amd64 embed 编译、重点 race 与受限管理员/代理真实 PostgreSQL 专项，
Python 3.12 的部署工具 173 项、候选工具 21 项及发布矩阵 11 项、Compose/Caddy fixtures。
数据库仓储全量实际执行于本机独立 PostgreSQL 17.11/Redis 7.4.7 Unix socket，并由 harness 创建/清理每次独立数据库，
867 个顶层测试通过、60 个跳过；这不替代生产 PostgreSQL 18/Redis 8 与目标镜像验收。
全量 integration、最终 unit 和真实 Nginx 均已通过，具体计数及提交/CI 证据见下方追加；不沿用旧基线的通过结论。

安全：govulncheck 1.10.0 报告 0 可达漏洞，另有 6 项依赖模块通告无可达调用；生产前端依赖审计为 0 漏洞。
全依赖审计由原 30 high/3 critical 降至仅 1 high：`picomatch` 的
[GHSA-fc5q-39xc-vjpf](https://github.com/advisories/GHSA-fc5q-39xc-vjpf)。2026-11-18 同时核对 npm registry
和 GitHub 公告：最新实际发布 4.0.7，受影响范围 `<=4.0.7`，公告 `first_patched_version=null`。
审计响应提示 `>=4.0.8`，但实际无该发布，不能把不存在的版本写入锁文件。公告引用的 PR 194 仍 open，
其作者也明确单分支 `+(*a)` 仍可指数回溯，不能当作修复补丁。
CI 审计已扩展至全部开发依赖；原空豁免清单保持不变，本地同一审核脚本明确失败。发布继续阻断，
不切生产、不登记候选、不改部署审核为 approved。最终目标镜像、生产备份/迁移/切流均未执行。


2026-11-18 继续实施：用户授权修复前端依赖、回归通过后上线。基于最新 main
`02f7aeb85a83f012288d2980a31f26718ffd46f7` 的独立工作树适配旧整合改动，保留已上线
共享订阅、分组阈值及采集宿主。已执行迁移 266/267 原样保留；本轮未执行的六项迁移
按原顺序顺延为 268–273（Gemini、受限管理员、多图计费、MCP、历史加价、提现幂等）。
下文旧验证中的 266–271 是当时编号，不能替代新基线回归。独立任务的档案筛选及停用读取改动未纳入。
本段是新基线适配开始时记录；当前结果以本节顶部验收及下方提交/CI 记录为准。


2026-11-18 上线前复核更正：下文“源码完成”和 11 月 15 日测试结果仅针对旧基线
`56dc80bd40322651706d491535fe397c258e7f93`，不能代表已经兼容当前主线或生产。
远端 main 已为 `02f7aeb85a83f012288d2980a31f26718ffd46f7`；SSH 只读确认 Nginx 指向蓝槽
8081，运行镜像 revision 为 `cc4c907e1c264403e870d52367316399788fe4e1`（r17.11），入口 ready。
当前工作区缺少共享订阅额度、分组长上下文门槛等新增实现的 18 个路径，另有 37 个路径仍为旧基线；
对两边同时修改的路径进行临时文件三方预检，18 个路径存在文本冲突，尚未写入源码或解决。
线上 r17.11 记录已执行 `266_batch_image_subscription_billing.sql` 和
`267_group_long_context_pricing.sql`，当前官方适配又占用 266/267；需保留已执行文件及 checksum，
重新安排未发布新增迁移并验证升级/回退，不能直接覆盖上线。

本次重新执行前端 audit（当前可用 pnpm 11.25.0，仅扫描，未安装或改锁文件）：全依赖 30 high、
3 critical；生产依赖 high/critical 均 0，另有 1 moderate、1 low。当前 CI 安全工作流的前端步骤使用
`--prod`，因此开发依赖阻断是本次已确认的发布要求，不能声称该步骤会因开发依赖自动失败。
远端 [Security Scan 43850212636](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/43850212636)
实际失败项为后端 govulncheck，前端步骤成功；这是远端 main 的结果，不是本工作区已运行 CI。
本机 Docker daemon 未运行。用户本次授权“没问题就上线跑 CI/CD”；目前条件未满足，已询问是否
将此前明确暂缓的前端依赖升级纳入本轮。未提交、未推送、未触发新 CI、未修改生产或迁移账本。

来源固定为官方提交 `dab829a4e9b7d1cc307189aea8b0319eb29e29d0`，本项目合并前基线为
`56dc80bd40322651706d491535fe397c258e7f93`。用户确认官方功能默认纳入，并已逐项裁决当前
已发现的产品差异。Cyber 会话屏蔽采用官方行为：按 API Key 隔离，使用 transcript 历史长度
匹配；屏蔽记录 Redis 读写失败时放行请求。因此不保留本地额外的跨 API Key 用户共享、故障时
拒绝请求和 transcript 溢出时阻断。该屏蔽仅在命中时于账号选择前拒绝请求，不改变正常账号路由。

本轮官方功能与逐项行为适配已完成工作区实现及全量 unit 验证；尚未提交、未推送、未部署，也未形成正式发布候选。
Docker 全镜像构建受 Docker Hub token 请求超时阻断，前端开发/测试依赖漏洞按用户决定留待后续处理并保留发布阻断。
用户另确认采用官方站点订阅开关及默认值、官方同步配额写库、
官方账号映射缓存并补并发安全、官方 Cyber 屏蔽格式与 transcript 匹配。该开关只控制订阅界面，不改变既有 API
订阅计费或正常路由。Cyber 官方策略按 API Key 隔离，屏蔽存储读取失败时放行请求；移除本地额外的用户级共享、
故障拒绝和 transcript 溢出阻断。

用户进一步确认 GPT-5.4 长上下文计费按官方默认；账号开关显式设为 true 或 false 时覆盖分组，未设置时跟随分组。
OpenAI 上游账号成本统计独立于客户售价开关。用户确认按官方移除 Codex OAuth `machine` 指纹模式；此决定只针对
本次 v0.2.20，不覆盖老板版 r27 的规则。模型广场保留本地按活跃且可调度账号实际供给过滤，不展示没有可用账号
支持的模型。上述产品选择已确定，仍需代码与回归验收。

当前工作树包含大量未提交移植；源码整合完成不代表存在结果提交或可发布版本。已修复一批明确的截断/重复代码，包括 Responses 非完成终止
响应提取、DeepSeek 请求体归一化、Anthropic usage 同步、图像响应重复字段、仓储查询参数及 scheduler cache 计数，
并补入配额缓存与 Anthropic Fable 专属限流片段。新增工具输出图片迁移逻辑复用既有图片提取器，但尚未通过其专项
回归。按已确认本地要求，从本项目合并前基线恢复模型广场精确模型名与输出 TPS 汇总；恢复 OAuth refresh lock 的
lease token 比对释放，避免锁过期后旧 owner 删除新 owner 的锁；补回用户质量测试模板 handler、HTTP upstream 请求
helper 与 Gateway 流错误 code 入口。这些恢复项只完成了局部回归，尚未整体验收。

此前前端类型检查及全量 Vitest 361 个文件、3010 项通过；GPT-5.4 账号/分组覆盖、上游账号成本统计、Grok 媒体资格、
OpenAI OAuth 交换连续性、Cyber 流式策略与 HTTP 响应归属持久化等 service 定向 unit 通过。早先记录的
`go build ./...`/Wire 与 repository 编译失败已在当前工作树验证为通过：`go build ./...`、Wire 检查及
`go test -tags=unit ./internal/repository -run '^$'` 均通过；旧失败留作历史，不代表当前状态。
2026-11-11 全量 service 套件失败是当时的阶段记录，不能代表当前状态。当前收尾结果见下方验证清单；
由于未提交且发布门槛仍阻断，不登记正式 `v0.2.20` 发布或部署。

2026-11-11 追加复核：修复了操作恢复路径退化为普通 OAuth 刷新、未保持原凭据代次校验的问题，恢复专用
错误账号入口及条件恢复写库；恢复 worker 现在在锁内重读后仍要求 credentials 与扫描快照一致。
同时移除 OpenAI 运维默认模板 UI 中残留的 `machine` 选项。修复简单模式账号列表组过滤缺少前置校验、
OpenAI quota auto-reset 在部署 standby 时仍读取依赖，以及 OpenAI gateway URL 校验 nil config panic。
容量退避回归发现容量错误缺少单账号重试上限、
结构化错误码优先级不严及 Chat Completions 未接入每请求三次总预算；已补齐容量分类、状态边界与预算，
避免认证/配额错误被通用消息误判。历史迁移 223 保留不改，历史 `machine` 值由运行时按无效模式回落 `off`；
产品规则仍不涉及老板版 r27。

追加验证通过：`go test -tags=unit ./internal/service -run 'TestCapacityBudget|TestSelectedModelCapacity|TestOpenAIOperationsRecovery|TestRefreshIfNeeded' -count=1`；
`go test -tags=unit ./internal/handler -run 'TestCapacityRetryBudget|TestFailoverStateCapacityStopsAtThirdFailureWithoutAccountEviction|TestCapacityBudgetThroughRealHTTPHandlers' -count=1`；
`go build ./...` 与 Wire 检查；repository 包编译；管理员 OpenAI 运维弹窗 4 项 Vitest 与单文件 ESLint；`git diff --check`。
账户编辑弹窗 Vitest 仍被现有 mock 缺少 `resolveOpenAIWSModeConcurrencyHintKey` 导出阻断。
三次 `go test -tags=unit ./internal/service` 全量运行均失败；已修复两项实际 panic/边界后，最新运行仍因调度质量/busy
账号预期、OpenAI picker 重复发现、Codex 探针 UA 断言、Grok/DeepSeek 映射、Grok 默认并发、缺 atomic account repository 的
旧创建 fixture、重复账号简单模式错误、overages 清理、长上下文缺省、部署 shutdown join、fallback 权限、Anthropic thinking
block 清理、缓存 token usage 归一化等多组失败而退出；usage 测试随后 panic。账户列表 simple-mode nil fixture panic、
CommandCode nil config panic、quota standby nil dependency panic 已分别修复并定向通过。不得以改断言掩盖真实行为，未完成各项根因分类。
截至该次复核，尚未完成全量前端类型与测试、race、数据库集成、镜像构建、
完整官方行为逐项验收；当前收尾结果以本节后面的清单为准。

本轮追加修复 Anthropic 流式 Responses 转换保留 `message_start` 旧 input 用量的问题：当 `message_delta`
携带 prompt/cache 总量字段及归一化后的 `input_tokens: 0` 时，显式用量现在可以覆盖旧值，避免 Kimi 全缓存
输入被重复累加。`TestAnthropicChatStreamAuthoritativeUsage` 和
`TestHandleResponsesStreamingResponse_NormalizesTerminalUsage` 定向通过。调度测试仍未通过：近期质量选择
在真实选择入口只命中一个账号；忙碌 API Key 的粘性逃逸也仍返回原账号。全量 service unit 运行再次失败，
除上述调度项外还包含 shadow account 测试夹具、Antigravity 工具混合断言、OAuth refresh 持久化错误链断言，
并在 `TestOAuthRefreshPersistenceCompatibilityPreservesSnapshotOnFailure` 中 panic（nil `SetTempUnschedulable`
fixture）。随后尝试将兼容 OAuth 写库失败包装为 provider-cycle 终止错误，但两项 persistence 回归仍失败：
当前刷新重试路径收到的错误未带该终止类型，仍重试并触发不可调度写入；fixture 对应的 panic 也仍存在。
不能记录为修复。上述失败尚未逐项定根因；不得把定向通过写成 service 套件通过。本轮仍未完成全量后端/前端、race、
数据库集成、镜像构建或完整官方行为清单验收。

### 当前收尾状态与可审查清单（2026-11-15）

本段更新前面 11 月 11 日的阶段状态，历史失败记录保留。目标与合并前完整提交仍为本节开头的两个 SHA；
当前分支 `codex/integrate-official-v0.2.20`，工作区尚未提交，**没有结果提交、推送或部署**。
采用逐行为适配，不是整树替换或已经完成的 Git merge。官方相对上一官方固定 ref
`upstream-official-v0.2.17` 的范围为 228 个提交（含 merge）、687 个变更路径；提交/文件数不是验收数量。
工作区还含独立采集插件、提示词审计等任务，不能使用 `git add -A` 将混合改动作为本次结果提交。

下表按产品行为归并官方更新与本地适配；“已接入”指工作区源码，不代表生产采用或真实供应商验收。
全量提交与路径可按固定 ref 复核：
`git log --oneline upstream-official-v0.2.17..dab829a4e9b7d1cc307189aea8b0319eb29e29d0`、
`git diff --name-status upstream-official-v0.2.17 dab829a4e9b7d1cc307189aea8b0319eb29e29d0`。

| 行为范围 | 本次采用/保留 | 当前验收或限制 |
| --- | --- | --- |
| 受限管理员密钥 | 接入官方按操作/资源授权与全权兼容确认；保留本地组权限、触发器与事务原子性 | 真实 PG 覆盖跨组拒绝、关联优先级保持、提交失败回滚；账号创建副作用延迟到外层事务提交后 |
| 管理 MCP | 接入 OAuth 授权、同意页、连接管理、无状态客户端注册及 SDK 安全补丁 | 前后端套件覆盖；未执行外部 MCP 客户端实连 |
| 注册与鉴权 | 精确邮箱黑名单及已注册用户批量禁用；管理员保护返回 400、坏密钥/客户端取消错误归类 | 后端 unit、前端套件覆盖；不批量操作现有用户 |
| GPT-6.1 Terra / Codex 导出 | 采用模型描述、effort 校验、兼容缓存键、OAuth 长上下文豁免；导出保留图片和联网搜索配置 | 固定官方目标源码与测试；不跟随后续 main |
| GPT-5.4 长上下文售价 | 账号显式 true/false 完全覆盖分组，缺省继承；历史 OpenAI API Key 的 false 按官方迁移改 true；上游账号成本独立 | 270 在隔离 PostgreSQL 验证改值及重复执行无副作用并回滚；之后可手动关闭 |
| GPT Image 2.6 与图片路由 | 接入原生链路、账号测试参数、1K/2K/4K 尺寸分流与粘性归属 | 后端套件覆盖；真实生图未测 |
| 多图计费 | 按上游实际返回图片数及端点/定价模式计费，渠道按次档保留 token 信息，Gemini fileData 图片计数 | 迁移 268；仅本地隔离库验证 |
| Responses / HTTP / WebSocket | 非流式 incomplete/cancelled 返回 JSON，无 Content-Type SSE 识别、每轮首字、内容字段与 reasoning 保留、强制模式跳过探测 | 保留本地智能路由、首有效输出/断线结算和容量三次预算 |
| 传输与资源限制 | 官方传输错误冷却开关、请求体读取超时、413 自定义透传优先、multipart 超限拒绝、SSE/EventStream 边界、异步图片内存预算；保留未到期的本机账号运行时冷却 | 本机冷却在数据库快照无冷却字段时仍有效至本机期限；定向回归通过 |
| Cyber 屏蔽 | 用户选官方：按 API Key 隔离、记录格式与 transcript 前缀长度匹配；Redis 故障放行 | 不保留本地 fail-closed/用户共享/前缀溢出阻断；HTTP/WS/换账号路径及 race 已覆盖 |
| 账号映射和调度快照缓存 | 官方签名/缓存方向，加并发安全、共享快照写时复制 | 定向 race；保留本地凭据代次/CAS、人工暂停、救治与质量范围 |
| 平台配额结算 | 官方同步数据库写入；保留计数清零语义及失败可观测性 | 不再独立异步写库；通知使用有界 worker，退出单独等待 |
| Gemini / Vertex | 同账号重试可配置、显式缓存绑定重试、模型声明列表、工具媒体保留、分组生图开关、Vertex 配额 | 266 为官方迁移 246 改号；保留本地额度、取消和计费保护 |
| Antigravity / Claude | JSON schema、原生 Gemini 流、非法工具调用、系统身份文本、额度窗口/Argon 展示及图片 500 范围；SetupToken 周额度、Cloudflare beta 和 UTF-16 指纹修复 | 后端/前端套件覆盖；不恢复 machine 指纹 |
| Grok | 模型目录诊断、CAS 保存、刷新隔离与响应模型审计、Voice 读错误、消息输入归一化、4.7 Fast 价卡 | 保留本地并发默认和账号权限/暂停保护 |
| DeepSeek / Kimi / 国产平台 | developer 角色、缓存 token、去重图片、V4 Pro 价格及频率型短冷却 | 保留已选老板 OAuth 冷却规则；API Key 按本地质量路由 |
| 站点订阅开关 | 用户选官方默认及可配置开关 | 控制界面展示，不停止现有订阅计费 |
| 用户 API Key | 接入官方批量编辑、额度重置与导出；恢复本地智能路由组增删/排序、group_ids HTTP 入参 | 真实 handler→service 回归；页面批量选择与智能路由组合测试通过 |
| 模型广场 | 保留本地实际可调度账号供给过滤、独立入口、币种/售价口径和精确模型监控；采用官方分组定价优先修复 | 不以价卡或通配符冒充供给；前后端回归通过 |
| 用量与运维 TPS | 保留缓存率/TPS 徽标、首字后时间口径；采用官方 8 位金额精度和 CSV 导出限流重试 | 运维真实 PG 聚合回归；无 TTFT、媒体与 Cyber 记录排除 |
| 界面与渠道状态 | 保留已选蓝灰视觉、首页/仪表板、cards 默认入口和历史 query；接入官方账户筛选记忆、渠道展示修复 | 430 文件/3509 项前端全量测试；未做完整浏览器视觉/交互验收 |
| 代理回退 | 官方过期节点连续回退能力保留；人工停用备用节点时停止并保留原绑定；本地浏览器 OAuth 线路保护、revision/outbox 同事务、锁内重读恢复 | service 与锁内仓储都在人工停用节点停止；真实 PG 回归通过，维护变更须刷新所有关联消费者 |
| 插件主动账号接口 | 恢复绑定/灰度范围、人工暂停、救治终止、冷却/代理与刷新后撤销检查；通用 metadata 去代理密码 | 插件与更新器专项 race；不改变原签名插件制品 |
| 反绕过 | 保留本地检查，并补回 Wire 的生产 Guard→Middleware→Router 接线 | Wire 生成、middleware 回归及 race；仅有源文件存在不足以证明上线生效 |
| 双实例部署 | 补回受管启动只验迁移、不自动 seed/改设置、价格本地只读加载、后台待机门禁和退出等待 | 新增待机空依赖回归；有限异步任务与 singleflight 尾部登记，新增日志保留任务也受门禁保护 |
| 备份、日志与后台任务 | 采用月归档/清理、日志保留与有界工作更新；备份恢复先提交状态再删除对象并与其他实例隔离 | 保留本地后台所有权；未连接真实对象存储备份/恢复 |
| 提现登记 | 新增 271 幂等 operation_id 唯一约束，同次重试返回首次结果，异用户/金额重用拒绝 | 仓储已有真实 PG 并发/重试回归；不改已执行的历史迁移 |
| 更新源与正式发布 | 保留本项目源、r17 整数序号比较、源码构建拒绝原地替换；接入官方冻结 SHA 并行构建流程 | 恢复五平台包/校验和/草稿发布、禁止构建 tidy、保留插件随包；simple 只简化镜像；11 项工具测试通过，未触发发布 |
| 安全依赖与 CI | 纳入 Go 1.27.4 修复；保留 I18n 11、pnpm 11.21.0、SheetJS 0.20.3 及 workspace 安全覆盖；恢复“扫描失败不能当作零漏洞”的门槛 | govulncheck 未发现可达漏洞；前端开发/测试依赖高危项仍阻断发布，镜像构建尚未通过，不能以旧报告替代 |

#### 已裁决的行为冲突

| 问题 | 当前工作区与选项 | 完成条件 |
| --- | --- | --- |
| 本机临时冷却与未更新 DB 快照 | 用户确认保留本地冷却；数据库快照无冷却字段不能提前解除未到期的本机运行时阻断 | 已恢复请求级检查并保留粘性响应路径回归；本机期限过后仍由正式账号状态判定 |
| 历史加价 false | 用户确认按官方迁移将历史 OpenAI API Key 的 false 改 true，之后可手动关闭 | 迁移 270 在隔离 PostgreSQL 验证改值和重复执行无副作用，事务回滚；未运行生产迁移 |
| 停用备用代理 | 用户确认停止回退并保留原绑定；不得穿过管理员手动停用节点 | service 解析与锁内仓储实现一致；更新真实 PG 回归覆盖有无下一跳 |

#### 本轮验证与限制

- 收尾在 Go 1.27.4 下运行 `go test -tags=unit ./... -count=1`：64 个包、13,972 个顶层测试通过、109 个 skip、0 失败；
  包含本机临时冷却与数据库快照冲突回归。`go build ./...` 通过。
- 本机账号冷却、previous_response_id 粘性路由和停用代理 service 行为的定向 race 通过；
  隔离 PostgreSQL/Redis Unix socket 上完整 `ProxyExpirySuite` race 通过，包含人工停用备用节点的真实仓储用例。
- 前端完整 Vitest 430 文件、3509 项通过；随后 lint、类型检查及生产构建通过。构建输出已写入内嵌目录。
- 本轮专项：真实 PG 权限/代理/创建 race 44 项；插件/更新器 race 146 项通过、6 skip；
  Cyber/路由/service-handler race 117 项；智能路由 HTTP 入口 28 项，相关前端 41 项。部署/反绕过追加 race 94 项通过；缓存并发/质量测试 race 37 项通过。
- Python 工具 21 项、部署 Python 167 项、Apple/Compose 安全/网关环境/资源/Caddy shell 夹具通过。
  首次 Python 3.9 导入失败已改用 bundled Python 3.12 重跑；发现真实 audit 门槛遗漏后修复并重新通过。
- Wire、内嵌 web 测试与本机内嵌后端构建通过；最后一次前端重建后又完成 embed 测试及后端构建（日志 76）。源码 VERSION 保留基线 `0.2.17+r17.1`，
  这是发布前占位，不能代表本次官方同步完成或当前生产版本；测试构建显式使用 `0.2.20-integration-check`。
  不复用已分配 r17.6，也不在未冻结结果提交时预分配发布序号。
- 历史迁移无修改；官方 246–249 改号 266–269，避免覆盖本地账本；270 按官方行为调整历史值，271 为本次提现幂等适配。
  仅操作隔离本地/容器测试库，没有执行生产迁移或读取生产凭据。
- 最新真实数据库权限/代理/提现/运维专项 50 个顶层用例通过；本次另在隔离 PostgreSQL/Redis 环境执行完整代理过期 suite race，确认人工停用备用代理时原绑定保留。两项旧 outbox 断言恢复为已确认本地规则：代理变更刷新全部消费者，即使没有探针快照。之前四包 Docker 集成通过不涵盖后来恢复的全部本地保护，不作为最终整版验收。
  最终 Dockerfile 全镜像构建再次在 Docker Hub 匿名 token 获取阶段超时（日志 76），未进入编译；Go lint 已通过备用模块代理安装，按 CI 的 669ec02c 固定基线检查新增问题为 0；完整历史 lint 报告另存 `/tmp/sub2api-lint-full76.txt`，不能把新增门槛通过说成全仓零问题。
  没有完成正式五平台制品、真实 OAuth/收费模型调用、压力/生产故障注入或生产部署。

#### 追加发现并修复的合并遗漏与安全阻断

- pnpm 11.21.0、workspace overrides、SheetJS 0.20.3 和 `dev:deployment` 曾被官方 manifest 覆盖。
  已恢复这些明确保留项，CI 使用 packageManager，Dockerfile 重新复制 workspace 配置并保留可选 Linux OAuth runtime。
  不是把本项目工具链降到 pnpm 9。首次临时目录 pnpm 9 冻结锁检查失败，不能计为通过；
  恢复后用准确的 pnpm 11.21.0 重算必要锁条目并完成冻结安装，仅实际替换 xlsx 0.18.5→0.20.3。
- Bedrock 手动质量测试曾退回普通连通性 `hi` 请求，并未采集质量结果。现恢复完整题目、独立结果、
  完成标志检查及 2 MiB 响应上限，新增完整/截断/超限真实测试入口回归。
- scheduler 元数据已改为带 revision 的原子 Lua 发布，删除无人调用的旧异步 revision 写入助手及其仅测助手的用例；
  平台切换、部分失败与并发删除回归保留并通过。未使用的代理 fail-open 日志助手删除，不新增线路绕过。
- 现行漏洞检查曾发现 Go 标准库 `GO-2026-6859`（HTTP/1 MaxBytesReader header race，可致崩溃），
  用户确认一并升级 Go 1.27.4；当前 govulncheck 已无可达代码漏洞，但未部署生产工具链。
- 前端完整依赖扫描在恢复 SheetJS 后仍报告 29 high、3 critical（另有 25 moderate、3 low；这是扫描器计数）。
  涉及构建/测试依赖 Vite、Vitest、tinypool、rollup 等；用户确认本轮先完成官方功能合并，依赖修复另行处理。
  保留本项目空漏洞豁免表，未沿用官方过期或未经当前审查的例外；扫描失败不伪装为通过。
  生产依赖单独扫描结果为 high/critical 均 0、1 moderate、1 low；其退出码仍非零，不写成零漏洞。
  使用 pnpm 11.21.0 冻结安装后，430 文件/3509 项全量前端、lint、类型检查和生产构建再次通过。
- 用户确认前端依赖升级另行处理；当前扫描仍有开发/测试依赖高危项，保留发布阻断且未添加漏洞豁免。
  产品源码合并、CI 全绿和可发布分别判断；当前不能宣称整版验收完成或解除发布阻断。

本轮临时证据：`/tmp/sub2api-unit-all68.jsonl`、`/tmp/sub2api-unit-all72.jsonl`、
`/tmp/sub2api-frontend-all68.log`、`/tmp/sub2api-frontend-lint69.log`、`/tmp/sub2api-frontend-build69.log`、
`/tmp/sub2api-runtime-unit70.jsonl`、`/tmp/sub2api-runtime-race71.jsonl`、`/tmp/sub2api-integration72.jsonl`、
`/tmp/sub2api-tools70.log`、`/tmp/sub2api-release-tests75.log`、`/tmp/sub2api-lint-new74.txt`、
`/tmp/sub2api-vuln73.log`、`/tmp/sub2api-frontend-all75.log`、`/tmp/sub2api-pnpm-audit75.json`、
`/tmp/sub2api-pnpm-prod-audit75.json`、`/tmp/sub2api-embed76.log`、`/tmp/sub2api-build76.log`、
`/tmp/sub2api-docker-build76.log`、`/tmp/sub2api-wire71.log`、`/tmp/sub2api-embed71.log`、
`/tmp/sub2api-v020-unit-final82.jsonl`、`/tmp/sub2api-v020-race-final82.jsonl`、
`/tmp/sub2api-v020-proxy-pg-final82.jsonl`。
临时日志不作为永久制品证据；最终提交/发布仍需固定结果 SHA 和保留验收材料。

## 智商检测固定画框与彩色密钥选择（2026-11-04）

用户验收本地效果后授权提交推送；本次在现有 main 上直接提交，无新上游合并。
合入前本项目为 `1e20f3397cd1f1b2c7e43accef3747998b5de287`，功能提交为
`c7b8dd6cfa4d100986e33d636066000830384bb3`。管理员/用户共用固定居中 16:9 画框，
最大 36rem；内部 SVG 同时受视口宽高约束，避免方形/竖向内容滚动。用户 Key 选择复用
GroupBadge 展示厂商、套餐颜色及倍率，保留搜索，不显示密钥原文；无新依赖、迁移或后端改动。
相关工具/结果组件/管理员弹窗/用户页 4 文件 20 项、定向 ESLint、含类型检查的生产构建通过；
内嵌前端已重建，本轮最终 `go test -tags=embed ./internal/web` 通过。
模拟浏览器验证方形、竖向、固定 CSS 尺寸及用户横向画面，390px 窄屏无预览内部溢出，
CSS/JS 动画继续运行；未发送收费模型请求，未做全仓压测或生产功能验收。

推送前只读确认实际生产为 r17.8 `d039b65daaa62f2044bbe8a0b2b900e6d8cb0bca`，
Nginx 指向蓝槽 8081，入口与蓝槽 ready。候选审核从该实际 SHA 覆盖全部差异，包含主分支
已单独提交的模型广场修复 `220d8e92972c5c2a69a9c675531f6a4c902ac2bc`；未重复修改其源码。
数据、配置、插件及运行时不变，应用可回退；审核源固定本次功能完整 SHA，不沿用旧 r17.6 基线。
完整远端 CI 与候选登记尚待运行；未代用户准备或切换生产。实际推送与流水线状态完成后追加。

## 模型广场真实模型统计修复（2026-11-04，已提交推送、未部署）

用户发现 GPT 6.1 有大量调用却显示灰色，核查确认：原始小时聚合已有该模型数据，但广场
复用的监控矩阵按配置名单将其归入 `__other__`，前端再用完整模型名匹配失败。用户授权本地修复。
本轮起点 `785f9840d7564e0aad480801e3b59bc0d098390c`，无新上游合并或数据库迁移。

广场请求 `preserve_model_names=true`，后端仅在 `platform_group_model` 维度复制本次查询的
平台展示配置并清空模型展示名单，复用原有真实模型汇总；小时状态、成功率、延迟、忽略错误和
TPS 保持同一模型键。分组授权、平台/分组配置范围、吞吐隐藏及渠道监控默认“指定模型＋其他”
规则保留；无需修改生产名单或回填已有数据。前端接口两个可选参数改为同一选项对象，调用方已同步。

验证通过：service/repository/handler 三包全部 `TestChannelMonitorV2*` 与
`TestParseChannelMonitorV2*` 定向 unit；新增仓储回归实际串联服务与 SQL mock，覆盖名单内外
模型的独立统计、小时颜色、延迟、TPS、忽略错误及分组查询范围；服务/handler 回归覆盖请求
参数、配置不被修改和用户分组范围。前端相关 9 文件 82 项、类型检查、定向 ESLint、含类型
检查的生产构建，以及 web embed 测试和带 embed 的后端编译通过，配套内嵌资源已重建。
用户随后授权检查无误后推送；已在固定基线的隔离目录重建本次资源，并重跑上述 82 项前端
测试、三包定向 unit、lint、含类型检查的构建、embed 测试与后端编译，全部通过。隔离测试
首次因共享依赖超出 Vite 文件访问范围失败，临时配置允许该依赖目录后同一组 82 项全部通过，
未修改仓库测试配置。功能提交 `220d8e92972c5c2a69a9c675531f6a4c902ac2bc` 已推送至 `origin/main`。
原有质量测试等源码、文档和混合构建产物仍保留在工作区，未纳入本次提交；未改生产配置或部署。
未运行全量测试、真实数据库集成、生产浏览器或收费模型验收；线上仍需发布后核对。

## 手测后台状态与用户智商检测（已推送，r17.5 普通候选已登记，未部署）

本轮起点 `6b4ef50adf27825636efa2fd4446817c7aaca6eb`，没有新增上游合并。
用户要求测试后台继续并在结束时提示、默认 `gpt-6.1-sol`、用户左侧增加自测页面。
后续答复确认后台范围为关闭弹窗/切页后继续并站内提示，自测使用自己的 Key 正常计费，
与本轮实现一致；本次确认无需追加业务代码。
本地采用页面外任务状态与常驻站内通知，复用现有网关让用户用自己的 Key 正常路由/计费，
个人模板仅保存到按用户区分的浏览器存储；不开放管理员上游数据，不增加依赖或迁移。
关闭整个网页或刷新后的任务续跑未纳入；前端提示这一边界。既有 r17.4 上线记录不代表
本轮追加改动已上线。本轮用户授权提交 main 并推送，随后明确由其本人准备和切换测试；代理不执行准备或生产切换。
用户随后要求用户入口改名“智商检测”并优化排版：测试题目与检测结果共用右侧页签区域，
完成后自动显示结果，允许手动切回题目；本地已实现。后续复查修复重复通知、旧缓存结果遮盖
较新服务器结果、取消后的计费提示，整理新增代码；没有改变正常路由/计费或添加依赖。
本次最新相关前端 16 文件 83 项、受影响文件 lint 及含类型检查的生产构建通过，内嵌资源已重建。
此前本轮后端 handler 用户定向 unit、routes 包编译、web embed 测试和 embed 程序构建通过，
本次未改后端且未重跑。本地浏览器只使用模拟接口核对排版、深浅色、窄屏及页签切换；
未跑全量测试、性能基准、真实收费请求或生产验收；已有构建体积/Browserslist 提示仍保留。
追加部署弹窗列表展示调整：默认最新候选一条，可展开最近三条，历史清单不变。
相关部署弹窗/语言 3 文件 32 项、lint 和含类型检查的前端生产构建通过。提交前合并运行相关前端 17 文件 107 项全部通过；本次实现提交 `383aeb46a93f346e76340249740497a160ea2357`，直接提交 main，未制造额外合并提交；发布审核固定实际生产 r17.4 的完整 SHA。
提交前最终用户 handler 定向 unit、routes 编译与 web embed 检查通过。
审核提交 `4829a6101156ed19b8d218e24c685441dc98c966` 与实现一并推送，触发
[CI 41579694536](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/41579694536)，完整成功：
前端全量/lint/类型/构建、后端 unit/integration、真实 Nginx SSE/WS、Go lint、安全扫描和部署工具检查，
`Register candidate (never deploy)` 为 success。登记普通候选 `v0.2.17+r17.5`，标签
`deployment-candidate/r17.5` 固定 `ca62092b6c0911e8a3a90b1ef5343c561623234d`，
相对实现仅改变 VERSION。清单机器人提交 `ad0ae54e525796e915aa156847ec56e0eeef5120` 已拉取核对。
候选审核基线为实际生产 r17.4 `684a5da965bb4e3bd688aba06778c52d03cae530`；本轮只读现场
确认绿槽 revision 与该值一致且 `/readyz` ready。未连接生产库执行新程序、未准备镜像/备份、未切换；
线上刷新候选后由用户自行准备和确认上线。CI 成功不替代服务器最终镜像/现场兼容/新备份验收。

用户随后要求把鹈鹕默认题面改为创建 HTML、使用 SVG 绘制鹈鹕骑自行车的 2D 动画，
保留“不需要任何测试，只靠你自己完成，不要使用任何工具”要求，并授权上传远程。
源码提交 `b99163acad726d345ec25e42ab07c3377298b4c6`，仅替换默认提示及同步规则/实现文档；
已保存的全局模板和个人题目保留，不启用生成 HTML 中的脚本。本次未运行本地测试或构建，
静态差异及 `git diff --check` 通过，CI 结果尚待核验；不沿用上一轮绿灯作为本轮结果。
本轮只读核实 Nginx 指向 `127.0.0.1:8081`，对应蓝槽 r17.5
`ca62092b6c0911e8a3a90b1ef5343c561623234d`，`/readyz` ready；这是用户自行切换后的现场观察，
不是本代理执行的部署或完整验收。新普通候选审核以该实际运行 SHA 为 `previous_source`，
不再沿用 r17.4；未准备更新、未执行生产切换。

后续动画预览修复（2026-11-04 授权提交推送）：用户发现 SVG 结果静止，核实原转换器明确删除样式及动画标签；
用户选择支持隔离 HTML/JS，要求实现精简。用单一 iframe 播放路径替换静态图片转换，
管理员和用户复用；保留 SVG/CSS/内联脚本，沿用主页面 nonce，不放宽主站 CSP，
不授予同源权限，并限制外部依赖、嵌入与表单；只有完整回答启动，支持重新播放与销毁停止。
不完整回答及原始输出仍以文本保留。没有新增依赖、后端/数据库或部署流程变化。
本地组件/工具/语言相关 7 文件 26 项通过；追加切回题面销毁动画的回归后用户页 4 项通过，
合计对应 27 项。受影响文件 ESLint、含类型检查的生产构建、最终 web embed 测试通过，
内嵌前端已重建。保留现有构建分包/Browserslist 提示。
本地浏览器在模拟生产 nonce/CSP 下确认 JS 动画帧持续增加、CSS 动画生效，主站 DOM 与
存储读取受沙箱阻止，模拟 fetch 被 CSP 阻止；停止移除 iframe，重新播放创建新实例。
用户切回题面同样销毁播放实例，返回结果仍可播放。未调用真实收费上游，未做生产、
移动端或任意恶意脚本的完整安全审计；没有完全禁止沙箱自身导航的承诺。
2026-11-04 提交前重新合并运行相关 7 文件 27 项全部通过，受影响文件 ESLint、类型检查及
最终 web embed 检查通过；源码和内嵌资源未在上一轮构建后改变。远程只新增 r17.6 清单机器人提交
`b47819b980a8009a0d7750090023682784f69762`，已快进同步，没有新增业务代码或上游合并。
当天只读核实 Nginx 仍指向蓝槽 `127.0.0.1:8081`，revision 为 r17.5
`ca62092b6c0911e8a3a90b1ef5343c561623234d`，`/readyz` ready；新审核仍基于该实际 SHA，
不把已登记的 r17.6 当作已上线。用户明确授权完成验证后提交推送，生产准备和切换继续由用户本人操作。
实现提交 `748e48539ec62d0b27bc7c2a7933e1cd057eb308` 直接提交 main，合入前本项目为
`b47819b980a8009a0d7750090023682784f69762`，没有额外合并提交；审核元数据以该已存在的
实现 SHA 为 source、实际 r17.5 为 previous_source。CI `41673054464` 的前端、后端测试、
安全扫描及 Go lint 均成功；macOS `shell` job 在未分配 runner 时被取消，候选登记 job 因此跳过，
整体结论为 failure，未生成 r17.7 候选。随后于北京时间 2026-11-04 03:30 只读核验生产入口
已指向 r17.6 绿槽；该线上程序不含本动画预览修复。本轮未准备或切换生产。

随后重跑失败任务，CI `41673054464` 第 2 次运行全部成功，登记 r17.7
`ae92cd3fe63df31bc531a7a198447907e2b2b696`，清单机器人提交
`edb7b05f0cb04df4713223202916086b1df07afc`。但该候选仍按 r17.5 审核，用户已自行将
生产更新到 r17.6，准备任务 `job-037cf501dd2e44759ce7b3bcf79842e0` 因
`BASELINE_CHANGED` 被正确阻断；只读确认没有 build/release 目录，尚未构建、备份或切换。
本次重跑前未刷新审核基线属于审核遗漏，不是动画修复或生产保护检查失败。
北京时间 2026-11-04 03:54 再次核实入口与绿槽实例 ID 一致、ready，绿槽镜像固定
r17.6 `64e9cfdaec146bc5a8c08c98488fa4d8f3bdde49`；蓝槽为 r17.5、not_ready。
据此重新审核 r17.6 到 `edb7b05f0cb04df4713223202916086b1df07afc` 的全部差异：
仅动画预览前端/测试/语言/内嵌资源、文档/元数据及正常 VERSION 差异；默认题面在 r17.6
已相同，没有数据库/依赖/配置/插件/部署流程变化。应用源码及内嵌资源与已通过 CI 的
`748e48539` 相同，本轮只修订审核元数据及操作记录；保留 r17.7 不改写，重新分配候选。
完整 CI、新候选登记及现场最终镜像/备份验收仍须通过，准备和切换继续由用户本人操作。
重新审核提交 `2d83e35e124a08e56e59396894df6529dd878627` 已推送 main。
[CI 41707928765](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/41707928765)
全部成功（macOS 部署夹具、前端全量/lint/类型/构建/Linux embed 程序、后端 unit/integration、
真实 Nginx SSE/WS、Go lint、安全扫描及候选登记）。新普通候选 r17.8 固定
`d039b65daaa62f2044bbe8a0b2b900e6d8cb0bca`，`previous_source` 为实际 r17.6
`64e9cfdaec146bc5a8c08c98488fa4d8f3bdde49`；相对审核源只改 VERSION。
清单机器人提交 `ff21e5d6f72edddc373f190a7b09f2a1e14e53a5` 已快进拉取核验。
r17.7 历史记录未改写，生产最终准备/镜像验收/新备份和切换尚未执行，仍由用户本人操作。


## r17.4 专项构建、登记与上线（2026-11-03）

用户追加授权“没问题之后线上可以直接切换，尽量无感”，覆盖已说明的迁移 265、必要工具安装、
正式候选、新备份和验收后的直接切换。无新增上游合并；实现前本项目为
`0836b9e942d02e5cdb068c9256d1d18a2d16bda1`，原生产为 `f06a57de6ae4377919485e81811ca85ce3a35c76`。
部署实现结果 `f9142d4724876b22d7eb653230ef5f48ccd11a7f`，审核元数据
`196c93f1a906621850a7f777dee8b6d2fb7e40b4`，均已推送 main。

专项构建绑定实际生产到候选的完整差异，新增 `reviewed_files` 原始 SHA-256 核验，例外限定为
Dockerfile、Go 模块文件和固定 checksum 的新增迁移 265；普通发布、历史迁移、插件/浏览器
保护不放宽。最终镜像夹具先验证 265、历史账本/设置/插件不变及旧版在新结构上启动，
再执行原签名插件与协议往返。部署工具 167 项和候选工具 21 项通过。

显式专项 [CI 41562379366](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/41562379366)
完整通过：前后端安全、全量 unit/integration、真实 Nginx SSE/WS、前端全量/类型/lint/构建、
Linux embed 和部署/候选/macOS shell 检查。自动登记 `v0.2.17+r17.4`，固定源码
`684a5da965bb4e3bd688aba06778c52d03cae530`、标签 `deployment-candidate/r17.4`，
父提交为上述 `f9142d472`，差异仅 VERSION；清单机器人提交
`503cc2dec9e12cf335ce145766d404e3ca518600`。不覆盖旧编号，未创建正式多平台 Release。

生产备份后安装固定实现的五个工具，事务执行 265（账本 334→335、短锁等待、历史 checksum 不变），
以正式任务 `job-cf3263a73af84baeb95ea127adcea6a8` 重建最终镜像、完成真实隔离验收及新备份。
北京时间 10:22:41 独立任务 `ACCEPTED`，10:31:14 最终 `ACCEPTED_AND_RETIRED`：
先切核心、新旧请求并行自然完成，原蓝槽退为待命，绿槽单活插件/后台恢复，无全站维护或强杀。
数据容器身份、原签名包/信任/配置/绑定不变，仅新增 265；镜像/程序/备份摘要及回执见部署状态。
本次同时上线手动质量测试、依赖修复、协议 3、API Key 模糊 400 跨备用分组与模型广场美元口径，
不是仅上线测试按钮。用户报告已手动验证新功能，按其要求停止进一步代测；未把用户反馈冒充
代理收费请求或全供应商/移动端完整验收。依赖残留低/中等级及未触达漏洞边界见部署状态。

## 手动质量测试合入主分支（2026-11-03，当时未部署，后随 r17.4 上线）

用户确认糖果题面及“鹈鹕骑自行车 SVG”，授权实现后明确要求合入主分支、推送远程，
并允许服务器拉取和准备，禁止直接切换。本轮是本项目功能，无新上游合并；提交前本地及
远端 `main` 均为 `8a8d1a2d918d9022743ada1cf8c789544c832f69`，直接在 `main` 提交，
不制造额外合并提交。结果为 `c9bdf439266be6a69fb7f0024e035d99e04e281f`，已推送并通过
`git ls-remote` 核对 `origin/main`；本条完成证据在后续文档提交补记。

账号健康列新增手动质量测试入口，可编辑并保存糖果/鹈鹕题面、恢复默认，按账号、模型、
题型保存最近结果；展示回答、实际模型、参数、用量和耗时，SVG 使用净化后的静态图片预览。
参考答案不发送上游，默认糖果参考为 21；编辑题面后清除旧参考。完整流结束才记成功，
并发租约和运行 ID 防止旧请求覆盖新结果，手动测试不写探针/调度状态。同步中英文和内嵌资源。
新增迁移 `265_account_manual_quality_tests.sql`，因此不能进入普通无迁移快速发布；
生产迁移、最终镜像及插件隔离验收、候选登记和切换均未执行。

已通过定向 Go unit、race、隔离 PostgreSQL 全迁移与持久化/租约集成回归，前端相关 Vitest、
类型检查、定向 ESLint、生产构建，以及 Go embed 测试/构建和 diff 检查。
[CI 41498894167](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/41498894167)
已触发，部署工具检查、前端全量测试/lint/类型检查及前端生产构建通过；前后端安全扫描失败，
其余 Go 测试/编译/lint 在本次记录时仍运行中，不能记全绿。
前端本地复查确认现有 Vue I18n、decode-uri-component、follow-redirects 高危通告
`GHSA-83rm-6c8r-g728`、`GHSA-qr28-fpjm-wq7f`、`GHSA-mrwp-f3q8-3g9p`；
后端 CI 注释指出 `parseOllamaCloudUsageHTML → html.Parse` 调用链，具体通告尚待完整核查。
本轮未改变依赖或放宽安全门槛。未执行真实收费上游调用、完整移动端视觉验收或生产插件端到端测试。
本条不把既有版本的 CI、旧备份或旧 PREPARED 状态作为本轮证据。

服务器 `/opt/sub2api-source` 已从 `ed7ddbdd4982f3859eabb92b06e4838962bdda27`
快进到本次功能提交；固定源码归档与完整生产差异保存在
`/opt/sub2api-control/preparations/manual-quality-c9bdf439266b`，状态为
`SOURCE_PREPARED_ONLY`，不是受管 `PREPARED`。线上仍是原蓝槽 `f06a57de6`，
没有切换、生产迁移、生产工具安装或服务重启。现场与制品摘要见[部署状态](deployment-state.md)。

### 切换前专项检查（2026-11-03，未切换）

用户随后要求把切换到最新版本的准备逐项检查、验证，仍明确禁止切换。复核原 CI 后发现本轮
7 处新增 lint 问题，修正清理返回值的显式处理、错误文本、测试类型断言和等价条件表达式。
修正提交 `781cb1f2165226eb6b1136df7c0c0027bb54a798` 已推送 main，并固定为本次隔离验证源；
没有依赖升级、生产工具安装或生产迁移。该提交相对上一功能提交只修正上述 lint。
本地固定基线 golangci-lint v2.14.0 报告 0 issues；手动质量测试及智能路由/模糊 400 的定向 race、
部署工具 164 项和候选工具 21 项全部通过。

原功能提交 `c9bdf4392` 的 CI `41498894167` 最终完成：前端全量测试/lint/类型检查/构建、
Linux embed 编译、后端全量 unit/integration、真实 Nginx SSE/WS race 和部署工具检查通过；
lint 与前后端安全失败，候选登记跳过。修正提交 [CI 41500704818](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/41500704818)
lint、前端全量检查、后端全量 unit/integration 和真实 Nginx SSE/WS 回归已通过，前后端安全仍失败。
macOS shell 任务随后显示 cancelled（未核实取消原因），本机已执行同一套 shell 夹具、
164 项部署工具及 21 项候选工具检查并通过；不把本机结果冒充该 CI 任务完成。
后端本地 govulncheck 确认可达 `GO-2026-6860`，`golang.org/x/net v0.60.0` 的 `html.Parse`
被 Ollama 用量解析调用，修复版 `v0.62.0`。前端 Vue I18n 9.14.5 的通告没有 9 系列修复，
已公布修复为 11.4.14；另需评估 decode-uri-component 0.5.1、follow-redirects 1.16.2。
已询问依赖升级范围；在得到答复前不更换依赖、不添加漏洞豁免。现场检查、备份与隔离验收证据
追加在[部署状态](deployment-state.md)，本次没有触发上线动作或正式候选登记。
固定验证镜像已完成真实迁移后旧版往返、原签名插件及协议 1/3 共库接管，生产契约不变；
3.6 GiB 数据库备份在补齐原角色及引导身份后，保留所有者/ACL 的完整恢复通过，334 条迁移账本一致。
首次镜像组装及前两次恢复失败记录保留，复用失败材料的修正方式与实际制品身份见部署状态。

### 依赖安全修复（2026-11-03，未部署）

用户明确答复“允许修复依赖并验证”，本轮基线为
`0073cf99bdd12c6d30b5d6d798c912179f39790d`，不合入其他来源、不切换生产。
Vue I18n 9.14.5 → 11.4.14，同时升级消息编译器；decode-uri-component 0.5.0 → 0.5.1、
follow-redirects 1.16.1 → 1.16.2；x/net 0.60.0 → 0.62.0，Go 最小版本选择同步要求更新
x/crypto、x/sync、x/sys、x/term、x/text 和 x/tools。Go 工具链、插件和数据库迁移未改。
保留其他依赖锁定及历史 checksum，未新增漏洞豁免。

Vue I18n 新版运行时可以直接翻译测试消息，修正套餐卡片中以原始 key 为正确输出的旧断言；
新增真实中英文、插值/复数与 CSP 禁止动态 Function 的兼容回归。前端全量 343 文件/2750 项、
类型检查、ESLint、生产构建通过；Go 定向 race 覆盖 Ollama HTML 解析、代理/TLS、WebSocket
及手动质量测试。pnpm 生产依赖扫描 high/critical 为 0（仍有 1 low、1 moderate），
govulncheck 无可达漏洞、导入包漏洞为 0，依赖模块内另有 7 项未被当前调用路径触达。
修复结果为 `4aa8998cf381e6603ab2671e0e9e7ed975c4c6b0`，已推送 main，服务器源码目录
`/opt/sub2api-source` 已从上述基线干净快进到该提交。Go 模块校验、embed 测试/构建及固定
基线增量 lint（0 issues）通过。[本次 CI 41557664064](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/41557664064)
全部必要检查通过：前后端安全、前端全量/lint/类型/构建、Linux embed、后端全量
unit/integration、真实 Nginx SSE/WS race、Go lint、macOS shell/部署及候选工具检查。
候选登记按规则跳过，未发布或放宽专项门槛。
服务器按本次固定 SHA 重建独立镜像，镜像内回归、迁移 265 后旧版启动、原签名插件往返、
依赖故障就绪及协议 1 → 3 → 1 共库接管通过，状态为 `VERIFIED_ISOLATED_ONLY`；
夹具已清理，生产身份/入口/迁移/插件契约未变。新制品身份和收尾证据见部署状态。
此结果不构成受管 PREPARED：迁移专项准备、四个新工具正式安装及候选登记仍未执行，
旧备份已过期；没有生产迁移、切流或收费上游调用。

## 模型广场站内美元口径修订（2026-10-25，未部署）

用户明确 USD 应展示站内美元扣费额，并要求说明充值比例是否已计入；本地完成后授权合入主分支。
本轮为本项目修订，无新上游同步；提交前本地及远端 `main` 均为
`988859cb571191e5acc315151a1887e4c37668ce`，直接在 `main` 提交
`a645c1de7c881421904878c9a28893fe01dc5421`，推送目标为 `origin/main`
（`https://github.com/jzg-lab/sub2api-r3-fix`）；本条为随后独立文档提交。

本站 USD 显示生效倍率后的账户扣费额，不再除以充值倍率或真实美元汇率；CNY 仍按后台充值
倍率折算，充值倍率无效时仅 CNY 显示缺失。按钮、卡片及详情区分站内美元和官方美元，
说明移至列表上方，保留官方原价的真实美元及 6.70 人民币折算。删除重复页脚及样式，
同步中英文说明、现行规则和内嵌资源；没有修改网关扣费、充值、权限、依赖或数据库。
本地 7 文件/60 项定向测试、类型检查、定向 lint、生产构建及内嵌资源测试通过。
未执行生产浏览器验收或部署，不以本地验证代表线上效果。

## 主请求接入与后台所有权分离（2026-10-25，未部署）

用户不接受首次维护排空或所有者锁阻塞主请求切换。本轮以本项目
`2930eb41b7a8993fb08fc7965658c1e430420b7b` 为修改前提交，没有合并其他来源。
协议 3 将取锁从 `serve` 移至 `resume`；执行器先切本体，再由原巡检完成单活后台接管及旧连接
收尾。旧协议 1 的插件接管可延后，不能以全站维护解决，也不删除计费/业务/部署操作互斥。
更新最终制品验收、控制器旧任务阻断、页面说明与现行指南。原 r17.2 固定 SHA 不包含本轮修复，
不复用其过期备份、不改写历史候选或审核。

本地部署 Python 164 项、候选/工具 21 项、前端 11 文件/102 项、Go server/deployment race 通过。
本地独立 Linux 容器中的真实 Nginx 回归通过：旧 SSE/WS 超过 30 秒、新主请求持续成功，随后
插件所有权交接；真实双应用共库、依赖故障及重启回归通过。未执行生产切流、签名插件最终制品
验收或收费调用，不据此补写兼容通过。结果提交、完整 CI 与后续生产准备证据完成后追加。

首个结果提交为 `c82c9b032e0250675ba3dfd3f964583cf789470e`，已推送。
[CI 40131576708](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/40131576708) 的前端、
构建、增量 lint、安全和工具检查通过，但后端单测中的真实 Nginx 断言失败，未登记候选。
Nginx reload 时新 worker 首次响应不代表旧 worker 已停止接收新连接；修正测试，过渡期间仍
逐请求要求成功，原有 5 秒上限后严格要求新版响应，31 秒 SSE/WS 保留检查不变。
同时补齐协议 3 向协议 1 回退及失败恢复：按封存协议验证目标，失败时先恢复新版核心接入，
再待旧端自然排空接管后台。164 项部署回归、21 项候选回归、server/deployment race，以及
真实 Linux 双应用/依赖故障和 Nginx 9 秒/31 秒往返复验通过。完整 CI 仍须在修正提交重跑。

本次修正固定提交为 `a3d08ca42477f1a0bfac8edf710a0a64641ff7ba`。现行专项审核已重新绑定
该源码及实际生产 `f06a57de6ae4377919485e81811ca85ce3a35c76`，明确先切主服务、异步单活
交接及条件回退，不复用旧 r17.2 或将原签名插件最终镜像验收写成通过。本轮再次运行部署
Python 164 项、候选工具 21 项全部通过。生产还需另行确认安装四个已变化的工具文件，
重新准备后才可在后台确认上线。

主源码完整 CI `40132877402` 成功；专项审核提交为
`0546378f94fa3adcbeefc5efcd623199e1846180`。随后显式勾选专项登记运行的完整 CI
`40133998450` 全部成功，自动分配 `v0.2.17+r17.3`，固定源码
`7580a6f6413089d28d77292d3fab3a6785cc2760`、标签 `deployment-candidate/r17.3`。
候选父提交为本轮已审查主源码 `a3d08ca42`，差异仅 VERSION；机器人以
`633cb21f39105c9cd357e2a9e49d06662bba6dd9` 快进追加清单，未改写 r17.2 或创建正式 Release。
北京时间 05:45 已通过生产控制器和原应用管理员 API 只读确认新候选可见，线上仍为旧蓝槽
`f06a57de6`，没有工具安装、新准备或切流。最终原签名插件制品验收和新备份仍未执行。

## 专项候选入口与首次接入准备（2026-10-24，未部署）

用户要求将热切换及当前修复上线，同时补齐 CI/CD。以本地主分支 `d168bc8389f23fe32a1f797ab8b7c2c6e8556bc6`
为起点合并远端仅补记 CI 证据的 `ea7bf840ee5797283e207a55787c103fe31c291f`，合并结果为
`648c9b6bff64a9cd5f8562155c72662486d907e8`，双方历史记录保留。

追加显式手动专项候选入口：已审核完整源才可通过 `workflow_dispatch.publish_special` 自动
分配版本、测试并登记；普通 push 仍拒绝专项，后台普通准备仍拒绝专项。没有创建 Release
或把审核文件从 `null` 改为假通过。专项构建参数绑定实际生产/候选 SHA 和全部差异，仅为
同主次版本的 Go 安全补丁提供受审查例外；迁移、插件、模块依赖和其他 Dockerfile 内容仍阻断。

本次部署 Python 147 项、候选/工具 21 项、actionlint 和 diff 检查通过，包含 push 不能冒充手动
专项发布、真实临时 Git 远端的手动登记、SHA/差异漂移及不允许的 Go/Dockerfile 变化拒绝。
合并后的完整 GitHub CI、最终生产镜像/原签名插件验收及实际切换尚待执行；生产工具和配置
变化须按用户要求另行确认。线上当前仍为旧协议，首次接入不能宣称热切换。

上述候选入口提交为 `533f69cb744465b474f12e169ca14cff26c3d63e`，已普通快进推送到 main；
触发 [CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/40029170337)，尚不能作为最终发布通过证据。
随后只读预检发现直连服务清单摘要漂移：旧算法包含 ExecStart 的运行时间/PID，以及列表列宽；
当次上次暂停/恢复后的 PID/启动时间已变化，原记录的所有配置文件摘要、入口与插件契约仍匹配。
修正为排序规范化的持久 unit 清单、服务主文件/drop-in 与静态属性；未 reload 的文件明确阻断。
两次现场只读计算的新摘要一致，但尚未安装新算法或改写生产验收基准。

为保留“用户最后在后台确认上线”，追加 root 专用 `prepare-special`：只接受私有、完整 SHA
及全部差异绑定的人工审查，复制到新任务，仍执行实际构建/验收/备份后停在 `PREPARED`。
公开 API 不接受专项审查参数或维护命令；普通候选准入不放宽。追加后的部署 Python 149 项
通过，覆盖非私有/错误审核拒绝、手动准备停止位置、验收失败不进入备份或维护、真实配置变化拒绝。
这一补充尚未在生产安装，最终候选审核与首次接入仍待明确确认及最终制品验收。

专项准备补充提交为 `39906fcf59411fbe3aec83e3985672f20e14c8c1`，已推送。上一次完整 CI
发现新热切换测试中的 7 处 errcheck 问题；`10fe7ea05d668a8e5ac2bb9bf8027ae49280e641`
修正刷新错误处理和清理返回值，定向 server race 及固定基线增量 lint（0 项）通过并已推送。
本机没有 Nginx，因此不把该次定向包通过冒充真实入口验收；工作流追加明确安装 Nginx、
检查命令存在并运行 SSE/WebSocket 真实入口 race 回归。最终 GitHub 全量结果另记，不放宽门槛。

最终固定源码及工作流 `dd7884af727d510403a3b9021904107767a3d42e` 的
[完整主分支 CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/40030450428) 已全部成功：
部署/候选工具测试、Go 全量 unit/integration、前端 lint/类型检查/全量 Vitest（含模型广场）、
前端构建/内嵌测试/Linux 编译、固定基线增量 lint 及前后端安全扫描均通过。
GitHub Linux runner 实际安装并执行 Nginx，`TestLiveHandoffThroughNginx` 通过（9.13 秒），
覆盖真实入口下 SSE/WebSocket 切流及回切；这不是最终生产制品或原签名插件隔离验收。
连续推送的两个中间运行按并发规则取消，最新固定提交完整运行；未借用取消或失败结果发布。
审核文件仍为 `null`，候选登记任务按规则跳过；清单仍只有较早的 `release-r17-1`，
没有新候选标签、正式 Release 或生产切换。生产工具安装、Go 固定值及验收基准更新，
以及首次旧协议接入的维护/排空安排，已向用户提出确认，尚未获答复。
本条仅补记已完成的验证，不改变被测源码、工作流或候选审核。

用户随后回复“okk，允许”，确认上述生产工具安装、Go 构建固定值/验收基准更新，以及首次
排空等待改为 30 秒、排不空取消；最终上线仍留在后台确认。依据完整源码差异及已通过 CI，
以 `2a01c3d00` 提交并推送专项审核，绑定完整源码 `dd7884af727d510403a3b9021904107767a3d42e`
和生产 `f06a57de6ae4377919485e81811ca85ce3a35c76`，明确记录辅助审查者、维护者授权、
首次旧协议限制、条件回退，以及尚待完成的最终原签名插件隔离验收和新备份。
不将授权安排写成维护者已经亲自完成源码审查，也不把最终制品未执行项标记通过。

维护者手动运行 [40067115828](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/40067115828)
完整检查成功，但没有候选计划/标签，登记被跳过；不将这次绿灯当作已发布。维护者确认勾选
`publish_special` 重跑后，[40076471956](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/40076471956)
的 freeze、全量前后端/部署工具测试、真实 Nginx 回归、构建、增量 lint、安全及登记全部成功。
实际固定候选为 `r17-2` / `v0.2.17+r17.2` / `special`，源码
`f193a8abe0b185a4c17a483a20d88fc20916508c`，标签 `deployment-candidate/r17.2`；
其父提交为已审核 `dd7884af727d510403a3b9021904107767a3d42e`，唯一差异为 VERSION。
机器人以 `f576fb60c` 快进追加清单，GitHub Raw 已返回新候选；未创建正式 Release。
当次 Linux 检查制品名称也绑定完整 `f193a8abe0b185a4c17a483a20d88fc20916508c`，
不是仅测试 main 后套用结果到版本子提交。
最终生产准备另行记录，候选登记本身不代表已构建生产镜像、通过原插件隔离验收、备份或切流。

随后按已获授权准备上述固定 r17.2，生产任务 `job-233bda19866e4aedb94d639061fe3ce8`
完成受限构建、镜像内回归、原签名插件七项隔离验收、清理和新备份，最终为 `PREPARED`。
控制器及实际后台接口均返回 `actions=["activate"]`；源码/镜像/程序/回执封存及约 3 GB 备份
最后复核通过，备份有效至北京时间 2026-10-24 19:09:39。线上仍为 `f06a57de6`，
未切流、未执行生产迁移/插件升级；最终本人后台确认及实际首次切换结果仍待执行。
这次为旧协议接入验收，不宣称生产热切换已生效；完整身份与证据见[部署状态](deployment-state.md)。

## 本体热切换合入主分支（2026-10-24，当时本地未推送、未部署）

用户明确要求将本轮改动合并到主分支，本次不推送、不登记新候选、不操作服务器。
本地 main 起点为 `0ef6c31e8f161c5a134a5ed159df59475fba1f3f`；fetch 核对本项目
origin/main 为 `cafebf3f55b7994d72f863f84ed2fc283bd182e8`，本地落后 9 个提交。
将本轮实现保存为 `codex/live-core-handoff` 上的
`fd0f5d4226f9bd5f06594c261fb9abec4e002b55`，再合并已发布的项目 CI、安全补丁及其记录，
结果为 `a74e4b21955ea2b7df56d5987fa226ae173949ea`。仅有本页并行插入冲突，保留双方记录；
没有新增官方或老板版同步，也没有覆盖远端业务代码、候选身份或审核门槛。
按合并后的锁文件重新安装依赖并构建内嵌前端，资源提交为
`656998a420530773d1c66e81f206fe9c51130793`；本地 main 快进合入上述结果及本条记录。

合并后重新验证：部署工具 146 项、候选及工具 19 项、部署弹窗 23 项通过；Go server、
pkg/deployment、cmd/server 三包及 ManagedDeploymentService 定向 race 通过；前端正式构建
（含类型检查）、涉及前端源文件 ESLint、Go web embed 测试及非生成文件 diff 检查通过。
生成的 vendor JS 保留第三方模板字符串原有的行末空格，未手改带内容哈希的构建产物；
构建仍有既有分块体积、Browserslist 及动态/静态导入提示。

本次未重跑完整 CI、生产签名插件/执行器或真实收费调用；此前本地容器证据见热切换记录，
不将其冒充合并后最终生产制品验收。线上旧程序及固定候选不支持协议 2，首次接入仍须专项
安装与受控切换；不能因为代码合入 main 就认定线上已经可以热切换。未修改旧任务或生产数据。

## 项目 CI/CD 改造（2026-10-23，未部署）

用户授权现有仓库 main 自动测试/构建和固定 SHA 候选，确认自动分配版本、保留人工兼容审核、
固定基线增量 lint，并追加批准三项最小安全补丁。不包含生产操作或设置更改。
实施起点本项目及 GitHub main：`669ec02c6d720d86e3afe6a97a750dad776fad84`；
在同仓库 `codex/ci-deployment-candidates` 工作树实施，原开发目录的并行 OpenAI 修复及文档改动保留。
无新上游整合，不修改迁移、插件或生产控制器。

已提交的实施记录：

- `e511c9884521a0479388e18ce7db4d722a695c24`：CI、固定 SHA 候选/审核门槛、模型广场全量回归、
  Go 集成测试夹具完成异步任务计数、操作文档。
- `2f770251dc3ac68d1b2e2e3ebfa547864c595c78`：新格式正式标签计入序号，audit 失败不能放行。
- `c46ca8c0c1ed4764e6577980fe54aeb245b92c94`：获准 Go 1.27.3、DOMPurify 3.4.17、
  follow-redirects 1.16.1 补丁，锁文件无其他依赖漂移；CI 使用 Python 3.12。
- `ff3f02ce4f74ae5a6bfae7c4cc3a3f4a8beaf9f7`：Python 3.12 锁替换测试夹具避免递归 mock，
  不改生产锁实现或原防护断言。

排障证据：[首次真实运行](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/39930473483)
的前端检查/构建、Go 全量 unit/integration、增量 lint 通过，部署测试与安全扫描失败，候选登记跳过。
[补丁运行](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/39941232557)的前后端安全扫描通过；
Python 失败在本地 3.12.14 复现并修复，129 项部署测试通过。
Node 20 不满足 pnpm 11.21.0 的 >=22.13 要求，已统一 Node 24；这能解释运行期问题，
不能证明历史“零运行记录”的原因。设置页只读确认允许全部 Actions、默认令牌只读；没有更改设置。

本地候选/工具测试 19 项通过，含临时 bare origin 上真实 CLI 的标签分配、清单快进写入、重跑幂等；
另覆盖文档不升版、失败保留序号、修复新编号、并发 push 不覆盖、累计专项差异和未知审核阻断，
输出清单通过现有生产控制器的结构验证。安全补丁后 high/critical 为零，仍有 low 1 / moderate 1；
Go 可达漏洞为零，另有 7 项未调用的模块漏洞提示。没有增加漏洞豁免或改动 144 项历史 lint 基线。

2026-10-24 继续核验：固定 `7459352436290a552f29f580fe5d21de04666f68` 的
[完整分支 CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/39942072668)已全部成功，
候选登记按非 main 规则跳过。期间远端 main 前进到 `c3f081f716c023e397ca4453ac12ae3c9b45a654`；
合并保留其备用分组恢复代码与只读调查记录，只处理两处文档并行插入冲突；合并后的完整 CI 另行验证。

随后 main 前进到 `0ef6c31e8f161c5a134a5ed159df59475fba1f3f`，分支合并结果为
`c1f0e1e4282630f8decdac2a37f82ec7bfa21ffd`，保留首个手工候选及其版本和审核记录。
`ea2e28bf0` 将 `tools/`、CI 工作流和根目录/后端 Makefile 明确纳入专项阻断。
前一轮合并 CI 捕获新增路由表达式的 lint 问题，仅作逻辑等价的德摩根改写，未改变恢复行为。
上述固定合并结果的[完整分支 CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/40005126195)
已成功：全量 Go unit/integration、前端 lint/类型检查/Vitest/模型广场/构建、内嵌测试及 Linux 编译、
部署工具测试、增量 lint 和前后端安全扫描全部通过；候选登记按非 main 规则跳过。

主分支接入以远端 `0ef6c31e8f161c5a134a5ed159df59475fba1f3f` 为起点，已用普通快进 push
更新到 `cafebf3f55b7994d72f863f84ed2fc283bd182e8`；它与已通过分支 CI 的源码仅有三份
证据文档差异。[主分支 CI](https://github.com/jzg-lab/sub2api-r3-fix/actions/runs/40023813552)
由本次 push 自动触发，现已全部成功：前后端完整测试、集成测试、构建、增量 lint、部署工具及
安全检查均通过。freeze 实际报告 `MISSING_REVIEW`，候选登记任务按规则跳过。
清单仍仅包含原手工 `release-r17-1`，未分配自动候选标签或触发正式 Release。
原开发目录存在另一轮未提交改动，未强行 pull、暂存、覆盖或提交这些文件；本轮使用同仓库独立工作树。
本条为验证后的证据文档补记，不改变已测试源码、工作流、审核或候选清单。

自动审核仍为空，未为上述源码编造数据/插件/回退兼容结论；本轮未自动生成真实候选、正式版本或生产部署制品。
现有手工 `release-r17-1` 对应较早源码 `95248f3a02fe09e1c195fd4e2bd23cf3a0b64052`，
不含本轮 CI 或安全补丁；不能把新分支的 CI 通过套用于该候选。
正向登记使用临时 Git 仓库验证，未声称 GitHub 写清单、生产镜像/原插件隔离验收或后台按钮切换已完成。
此次依赖/部署测试差异需要专项审核，普通自动候选必须继续阻断；后续操作见[部署指南](merge-deploy-guide.md#项目-ci-与固定-sha-候选)。

## 首个部署候选 v0.2.17+r17.1（2026-10-24，已准备、未部署）

用户要求最新版能在部署更新的“可用版本”中获取，授权登记并推送候选；不包含准备、构建、
生产备份或切换。本轮无新上游同步、标签或多平台 Release。登记前 main 为
`c3f081f716c023e397ca4453ac12ae3c9b45a654`，线上执行器 active、强制刷新清单为空，
蓝绿槽镜像仍对应下表审核基线。

| 项目 | 固定身份 |
| --- | --- |
| 候选 | `release-r17-1` / `v0.2.17+r17.1` / `ordinary` |
| 官方命名基线 | 官方 v0.2.17，来源 `060d0160417782cd962a0c7f460f6cd4565d4916`，本项目选择性整合结果 `98d6cb09b22dec991296b0d69b2bf46acfb4c143`；不是全树无差异同步 |
| 目标源码 / VERSION 提交 | `95248f3a02fe09e1c195fd4e2bd23cf3a0b64052`，源码 VERSION 为 `0.2.17+r17.1` |
| 线上审核基线 | `f06a57de6ae4377919485e81811ca85ce3a35c76` |
| 候选清单提交 | `d92ebf04bfe723538dc824f858c7cf47037455d0`，已推送本项目 `origin/main`；本条文档随之后续提交入主分支 |

从审核基线到目标，业务改动仅包含模型广场供应商/分组联动和 OpenAI API Key 模糊 400 按组
恢复及 413 后续恢复修复，另含对应测试、内嵌资源、版本和文档；具体实现及已执行回归见下两节。
无迁移、启动期数据转换、依赖、插件协议/持久状态格式、运行环境、配置或部署工具变化，
回退不要求数据恢复；保留输出重放、管理员及明确拒绝边界。输出后断流归因缺口仍未修复。

本次新增验证：既有插件兼容/版本范围定向 Go 测试通过；候选源拉取、缓存、审核拒绝及
故障时保留任务结果等 4 项 Python 测试通过；实际候选通过 schema、源码版本精确匹配、
基线祖先关系、普通通道受保护路径和构建身份自检；`git diff --check` 通过。
未重跑此前未改业务代码的全量测试。最终镜像、原签名 Cookie Pin 0.3.20 的新旧隔离往返、
现场预检和备份仍由后续页面准备执行，不能把候选登记当作以上步骤已经通过。
候选首次推送后，服务器 GitHub Raw 分支 URL 暂时返回缓存的空数组；等待缓存更新后，生产执行器
`/status?refresh=true` 已返回该候选且 `catalog_error` 为空。

同日用户随后授权修复页面准备失败：补齐控制器验收清单，并修复部署工具将动态日志时间戳
当作版本身份导致的封存误报。固定候选源码不变，新任务
`job-0189e5310fb84d629554cf0f164c404b` 已构建、完成真实隔离验收和新备份，状态 `PREPARED`，
尚未切换；镜像/备份身份及运行工具的专项修复见[部署状态](deployment-state.md)。
当时工具源码与回归、文档修改尚未提交；现已随 `fd0f5d422` 提交，未推送或再次部署。

之后用户从页面发起切换，任务因旧协议 8 秒排空后仍有 2 条请求返回 `DEFERRED`，未部署。
用户明确所有插件允许暂停、本体要热切流；本地据此新增协议 2，将插件/后台单活与请求接入分离，
保留旧请求到 Nginx 旧 worker 和计费续作完成，支持验收失败反向交接及收尾记录恢复。
Python 146 项、Go 定向及三包 race、部署弹窗 23 项、前端正式构建、本地真实 Nginx SSE/WS
与无插件双应用共库夹具通过。新协议原签名插件、生产执行器验收未运行；本地实现现已提交 `fd0f5d422`，未推送、未部署，
未改变 `v0.2.17+r17.1` 的固定源码或其历史任务。首次接入须走专项，不重放旧失败尝试。

## OpenAI 模糊 400 按组恢复（2026-10-23，已提交推送、未部署）

用户在核查会话 `01a165bf-17b2-7293-aa72-48f6fda7450e` 后明确修订：组内最多额外换号
一次，恢复仍失败时继续多个备用分组，以减少客户中断。本轮为本项目本地修改，无上游同步；
实施基线 `main` 为 `669ec02c6d720d86e3afe6a97a750dad776fad84`。
用户在三项审查修复完成后追加授权合入主分支并推送；提交前已 fetch 核对远端 `origin/main`
与实施基线一致，直接在 `main` 提交，无需额外合并。结果提交为
`abbca5b0eee5b2728e3eb8b899fbcf976f3443f7`，已成功推送至本项目 GitHub `origin/main`
（`https://github.com/jzg-lab/sub2api-r3-fix`）；本条为随后独立文档提交。不包含部署。
旧版有限恢复的合入/部署事实保留在下节。

HTTP Responses 原生/透传与 WebSocket HTTP 桥安全首轮按当前客户套餐记录一次恢复机会。
第二个 API Key 再报模糊 400 或其他可切换故障时跳过本组，进入后续合格备用组；各组独立
保留一次机会，总预算和失败账号排除仍跨组共享。同账号兼容重试不重新开启，OAuth 原有
恢复不变；明确请求/策略错误、管理员规则、取消、输出及响应归属边界继续生效。
WS 组内自然耗尽时不再把请求级模糊 400 记为组故障；未增加账号健康惩罚、冷却或全局避让。
跨组成功仍沿用实际套餐计费、额度及成功亲和。无迁移、依赖、前端或生产配置修改。

本轮 `go test -race -tags=unit` 定向验证 service/handler 两包：214 个顶层测试、
含子用例共 573 项通过，无失败或跳过。覆盖原 96 组 HTTP 原生/透传、流式/非流式、
余额/订阅计费，以及新增三组连续恢复、第二账号 502、全部失败、总预算上限、跨组账号
排除、WS 单账号组耗尽和成功后单次结算。明确错误/管理员规则、OAuth 混合恢复、
智能路由、字段兼容、取消及首输出保护的定向回归通过。
`go build -tags=embed -o /tmp/sub2api-group400-server ./cmd/server` 和 `git diff --check` 通过。
调试中 WS 用例曾因夹具沿用简化模式（选号忽略分组）失败，改为标准模式并增加计费断言后
通过；未为迁就夹具改变生产选号。未执行完整测试集、线上收费复现或生产故障注入，
不能据本地成功用例断言该历史请求或任一实际备用供应商必然成功。

随后按用户要求修复三项审查意见：HTTP 413 的账号请求体大小限制不再被通用
`invalid_request_error` 提前截断，原生/透传/WS HTTP 桥均可继续备用组；上下文、策略及
管理员终止规则优先，原生错误落地路径也不重新放行被阻止的 413。共享错误判断显式接收
HTTP 状态，SSE 调用不启用这一例外。删除单次调用的 `nextSmartRouteGroup`，在调用处
设置跳组标记；三个入口复用恢复状态或已提取的错误消息，不宣称有可测的整体性能提升。

修复前隔离六项复现中，恢复后的透传与 WS HTTP 桥失败，四项对照通过。将复现纳入正式
测试，并增加 413 后第三组成功、计费单次结算、上下文/策略/管理员规则及 SSE 分类不变
回归；新增边界测试还发现原生最终错误处理会重新放行被阻止的 413，已一并修正。
最终 `go test -race -tags=unit` 定向执行 service/handler 两包，233 个顶层测试、含子用例
747 项全部通过，无跳过；内嵌前端后端构建与 `git diff --check` 通过。
未运行全量测试、未部署；客户输出后断流的健康归因与重连避让缺口不在这三项
修改范围内，继续保持前节排查结论，不将本轮修复描述为所有断流问题已解决。

## 模型广场供应商与分组选项联动（2026-10-23，未部署）

用户要求选择供应商后只显示实际包含该供应商模型的分组选项，并明确授权合入主分支及推送。
本轮是本项目的本地界面修改，无新上游同步；提交前本地与远端 `main` 均为
`c038e7ae3f6e23b009255b85e98323d7941d420c`。直接在 `main` 提交
`47e7625e908967ef99e1aac75b3b78a1846ca223`，目标为 `origin/main`
（`https://github.com/jzg-lab/sub2api-r3-fix`）；本条为随后独立文档提交。

分组选项按各组实际模型的平台过滤，混合供应商分组仍可见；切换供应商或目录刷新使已选分组失效时
恢复「全部」，取消供应商筛选后显示全部可见分组。复用现有目录数据，无接口、计费、数据库或
权限变更；前端内嵌资源已同步。分组交互 10 项测试、类型检查、定向 lint、前端构建、
内嵌资源测试及 `git diff --check` 通过。未进行生产浏览器验收或部署。

## OpenAI 模糊 400 有限恢复（2026-10-22 合入，2026-10-23 随 f06a57de6 部署）

后续状态：下述修复提交 `bfff47ae2` 是生产提交 `f06a57de6` 的祖先，2026-10-23 只读核查
确认其运行身份及真实有限恢复事件。下文“未部署”描述保留该轮提交当时的事实，
不再代表当前状态。此次故障、规则限制与未查明事项见
[会话 502 核查](deployment-state.md#2026-10-23-codex-会话-502-与有限恢复规则核查)。

用户确认按“OpenAI API Key、可重放且尚未输出时，模糊 400 额外换一个账号”的范围修复。
用户随后再次明确仅修改 API Key，确认无误后合入主分支并推送；不包含部署。
本轮为本项目修复，无上游合并；提交前本地与远端 `main` 均为
`befcae2162ffe8b8a5db53ceef0e4cb05855f28c`，工作区原有部署流程等修改另行保留。
新增原始错误分类、跨账号/套餐的一次恢复机会和限长结构化错误诊断；复用既有选号、
权限及计费流程，保留 OAuth、明确请求/策略错误、绑定会话及输出保护。无迁移、依赖或前端改动。
提交前复核收紧了共享预算及诊断的类型边界：混合套餐切到 OAuth 时保留其原有重试、等待和
恢复路径；OAuth 不触发新兜底、不增加本轮诊断字段，也不会重置 API Key 已用机会。
已直接在 `main` 提交 `bfff47ae2ee3bf8bb692717b8a5853c0354a4245` 并推送 `origin/main`
（`https://github.com/jzg-lab/sub2api-r3-fix`）；无额外合并提交，本条为随后补充的文档记录。
仅提交本次修复、回归和对应文档段落，其他任务的部署/前端修改仍留在工作区。尚未部署。

用户提供的“用户前台与计费系统选型 (2)/(3)”会话共享部分历史；最近执行在浏览器工具
初始化成功后的下一次模型调用失败，另有单纯进度查询成功记录。两条记录不是独立复现，
仅有 `upstream_error` 泛化文案，没有上游原始 code/param 或请求 ID；不能确认计划模式是根因。
原始用户日志 2026-10-22 16:36:02（北京时间）与共享历史的一次失败结束时间吻合，仍不足以
确定具体拒绝原因。生产只读 SSH 尝试在握手阶段超时，未读取线上日志或改变生产配置。

本地定向验证通过：service/handler 相关测试以 `go test -race -tags=unit` 执行，
包含新增 96 组 HTTP 原生/透传、普通/流式、同套餐/备用套餐及余额/订阅计费场景，
以及真实 WebSocket HTTP 桥首轮成功、再次 400、再次 502 的切换上限验证。
原有智能路由、字段兼容、明确错误透传和流式输出保护的定向回归通过；
`go build -tags=embed -o /tmp/sub2api-ambiguous400-server ./cmd/server` 及 `git diff --check` 通过。
未执行完整测试集、生产部署或线上复现；计划模式是否存在工具 Schema/历史内容兼容问题仍未确认。

合入前按固定主分支基线加本次暂存差异生成隔离源码，最终 service/handler 定向 race 回归
184 个顶层测试、含子用例 454 项通过，无跳过；包含 OAuth 原有重试/等待/粘性和三种传输的
API Key → OAuth 混合恢复验证。该隔离源码的 embed 后端构建与暂存差异检查通过。
原工作区一轮测试曾因同期未提交的 deployment 依赖编译失败；新增 OAuth 用例最初使用了
原预处理已删除的字段，调整为实际可触发原恢复路径的输入后复验通过，均未改 OAuth 原逻辑。

## 模型广场成功率时间线修复（2026-10-20，未部署）

用户要求有调用的时段按成功率显示颜色、无调用才灰色，并在本地修复完成后明确授权合入主分支并推送。
本轮是本项目修复，无新上游合并；提交前本地及远端 `main` 均为
`f3f5066383e68693de25e8ca0d0a68535520e59d`，直接在 `main` 提交
`5dbe976e8b561f1627b685e4f0060eeea57e1689`，推送目标为 `origin/main`
（`https://github.com/jzg-lab/sub2api-r3-fix`）；本条为随后独立文档提交。

修复将 24 个小时桶映射到固定 30 格而产生 6 个灰色空档的问题，卡片与详情均按实际统计桶显示，
复用可用率判断，保留单次调用、隐藏请求数和无数据状态；颜色不再使用综合健康分。
不改变价格、调用准入、监控权限、统计周期或数据库；同步对应内嵌资源。
其他任务的版本更新、价格稳定性调查及运维文档改动留在工作区，未混入本轮提交。

本地 7 文件/74 项定向回归、类型检查、定向 lint、前端构建和内嵌资源测试通过。
提交前以固定基线加本轮前端源码在隔离目录重建，最初缺少页面引用的法律说明文档，补齐同一基线
文档后构建通过，188 个资源逐文件摘要与已验证资源完全一致。未执行生产浏览器验收或部署，
生产仍以部署状态记录为准。

## Claude 别名定价稳定性修复（2026-10-20）

用户最初明确“OK，那你修复一下”，先完成本地修复及测试；随后明确“合并到主主分支，推送远程。然后部署”。
开始时本项目 HEAD 为 `f3f5066383e68693de25e8ca0d0a68535520e59d`；本轮没有上游来源合并，
提交前本地与远端 main 均为 `3966ebc8e08a2fa9f8f9921ef6128e92455307ea`，直接在 main 提交
`ed7ddbdd4982f3859eabb92b06e4838962bdda27` 并推送 `origin/main`；未产生额外合并提交。
仅提交本轮两个定价实现文件和新增回归，其他任务未提交的部署规划、版本展示及前端改动保留。
部署固定该完整 SHA，包含已在主分支的供应查询精简与成功率时间线修复；不包含第二期更新入口。
后续部署尝试因请求未排空返回 `DEFERRED`，正式运行版本仍是 `083053ab2`；无新迁移、插件或运行环境升级。

- `pricing_service.go`：Claude `-thinking` 别名在没有精确价时使用对应基础型号，兼容前缀及
  日期后缀；日期等价匹配和系列回退不再取 Go map 首项，保留系列优先级，规范键优先，同级
  候选按键字典序固定选择。已知模型识别不引入宽泛系列兜底，未知/伪造后缀仍拒绝识别。
- `billing_token_cost_request.go`：目录直算路径使用调用方已经解析的价格，避免同一阶梯探测
  在目录刷新前后混价；预解析结果缺价返回错误。分组/渠道价优先级、长上下文开关和模型策略保留。
- 新增 `pricing_lookup_stability_test.go`：混合新旧 Sonnet 价卡、精确别名覆盖、前缀/日期、
  固定回退、广场阶梯、200k 边界费用、分组开关、目录刷新及缺价处理。先在旧实现运行，复现
  别名识别失败、回退选择不稳定、阶梯缺失及预解析价格被忽略，再修正实现。

验证结果：

- `-race -tags=unit` 的定价、计费、模型广场、响应模型取价及 handler 定向回归通过：
  701 个顶层测试、1732 项含子用例，无跳过。新增稳定性用例另连续执行 20 轮，通过
  100 个顶层执行、280 项含子用例；覆盖同一模型反复取价、阶梯与费用一致性。
- `go build -tags=embed ./cmd/server` 通过（输出放在临时目录），格式和定向差异检查通过。
- 尝试服务层全量 `-race -tags=unit`，不能记为通过：邮箱绑定用例
  `TestAuthServiceBindEmailIdentity_AllowsOnlyOneConcurrentAliasVariant` 报告测试缓存替身的
  并发竞争，之后整套运行达到 300 秒总超时。使用上述基线的定价及邮箱相关源码做 Go overlay
  单独重跑 10 轮，也复现该竞争；本轮未修改邮箱模块，不把它算作定价修复引入的问题或已解决项。

本地日志为 `/private/tmp/sub2api-pricing-stability-before.jsonl`、`*-focused-race.jsonl`、
`*-repeat.jsonl`、`*-service-race.jsonl` 和 `*-baseline-email-race.jsonl`；基线覆盖目录
`/private/tmp/sub2api-pricing-baseline.BE2ku6/`，未回退或改写工作区已有改动。
没有调用收费上游、读取或改写生产账单，也未完成历史真实扣费影响审计；本地测试不能证明旧账无误。

发布前使用固定 `ed7ddbdd4` 的独立源码归档重新验证：701 个后端顶层测试、1732 项含子用例
通过 race；模型广场前端 3 文件/20 项通过；部署工具 40 项通过。没有把同期脏工作区作为发布输入。

最终 Linux 镜像构建及隔离插件路径、PostgreSQL/Redis 就绪失败、真实新旧版本往返通过，
候选镜像 ID 为 `sha256:c16fb95e5e26eb1e1bd88c123fb670c400f461466386bcb618ef44953b5dc47f`。
08:25:43 首次独立任务因 DNS 解析超时在维护前 `PREFLIGHT_FAILED`；复查旧服务和公网正常，
未放宽检查，保留原记录后重新备份、准备同一制品。08:33:16 第二次任务因 8 秒内仍有在途请求
返回 `DEFERRED`，旧应用未停止，入口与两套后台恢复，维护采样约 9 秒。新修复、供给精简和时间线
修复均尚未上线；本次并非成功部署。制品、备份和内外恢复核验见
[部署状态](deployment-state.md#定价修复准备与延后2026-10-20)。

## 更新入口缺陷修正（2026-10-20，本地未提交）

用户认可二期计划后授权开始修改，随后授权维护者决定技术推进顺序。本轮先修复现有更新入口
可复现的问题，未合并新上游、未创建发布标签、未部署；起始本项目提交为
`f3f5066383e68693de25e8ca0d0a68535520e59d`，结果尚未提交。

- 更新/回退查询改为本项目仓库，拒绝来自官方或缺少来源字段的旧缓存。
- 源码及未知构建类型在后端拒绝原地更新和回退；传统 release 二进制安装流程未改成容器部署。
- 使用现有 SemVer 库修正补丁号和预发布比较；本项目新格式按自有整数序号比较，
  新旧格式混用需另核验身份，不据官方版本号猜测项目发布顺序。
- 前端保留检查警告、失败后清除旧操作状态，移除指向官方包的手工回退命令。

后端及前端新增回归先复现失败，再实施修正；具体回归与边界见
[当前实现](local-customizations.md#更新入口缺陷修正本地未部署)。
后端 `-race -tags=unit` 定向验证覆盖更新服务、管理员系统 handler 与插件兼容：25 个顶层用例、
含子用例共 46 项通过；前端版本组件、app store、两种语言消息编译及键冲突共 4 文件/39 项通过。
前端类型检查、定向 lint 和生产构建通过；构建输出至独立临时目录，未主动覆盖同期任务的内嵌资源。
未运行真实 GitHub 下载/程序替换、浏览器管理员端到端、真实容器切换或整库恢复；
测试使用本地替身，没有读取线上凭据或对生产服务发请求。后续发布仍需固定提交并重新构建/验收。
未改 VERSION、插件校验、数据库迁移、生产配置或独立部署工具；二期自动准备与按钮未交付。
同期其他任务的模型广场修改、内嵌资源和 OpenAI 出口规划予以保留，不将其算作本轮变更。

## 终端部署操作整理与状态修正（2026-10-20，本地未提交）

用户明确目标为不依赖 AI、手动完成部署切换。此前实施误将其理解为接受 SSH 作为第二期交付，
用户随后明确纠正为页面按钮；本节保留已发生工作，不再将该误解记录为用户授权。
本轮无上游合并、无新发布或部署，未分配版本号；结果尚未提交。

- 在原部署指南内固化准备交付、用户确认切换、断线重连查询、外部验收及受限回退步骤，
  不再要求把 SHA 发给 AI 才能发起操作。这些步骤现在只作维护备用，不能代替页面交付。
- 只读确认服务器现有工具、私有配置和容器状态；历史隔离脚本仍包含固定版本及测试目录，
  没有把它们包装成可用于任意新候选的自动准备入口。实际证据见部署状态。
- 复现 `fast_deploy.py status` 对过期备份仍打印 `PREPARED`；只修正状态展示为准备快照、
  备份时效和“未查实时现场”，保持正式切换检查、数据与恢复行为不变。
- 新增状态回归 7 项：过期、正常窗口、未来时间戳、到期边界、配置窗口、历史结果及未准备。
  修复前 6 项失败；修复后部署工具共 47 项通过，CLI 帮助与差异检查通过。
  将本地脚本经 SSH stdin 对服务器旧回执执行只读 `status`，输出与历史身份/结果一致；
  未安装新工具或改写封存文件，未运行新的构建、验收、备份或切换。

当时完整的“新 SHA → 自动准备 → 用户切换”与页面按钮尚未交付；追加实现见下节。
同期定价、模型广场及其他工作区内容保留，不混入本轮代码变更。

## 第二期部署按钮追加实现（2026-10-20，本地未提交）

**2026-10-22 最终决定：** 用户明确改为同机两个应用共用数据库/Redis，先暂停插件和后台任务，
切换流量后再恢复。已开始以 `handoff` 模式替换执行器和按钮接线，复用原插件包，不恢复插件缓存迁移。
本轮仍无上游合并、发布号、提交/推送或生产安装；当次验证与缺项见部署状态。
本次 Python 96 项、前端 99 项及类型/lint、后端六包全量单测和五包定向 race 通过；
本机实际双后端共库/Nginx往返/依赖故障/重启待命验证通过（65.8 秒含构建），原插件签名源码不变。
正式制品、原签名插件组合、业务计费和 Linux 独立任务/页面端到端验收尚未完成，不标记已部署。

2026-10-23 用户确认修复最后复查的三项问题及三项效率改进。本地追加共同计费排空、主动
刷新、恢复解冻重试、数据重启身份核验、轻量巡检和移除重复开入口；不修改插件/迁移，不增加
上游合并、发布版本或结果提交。本轮实际验证继续写入部署状态，历史通过不代替本轮验收。

同日用户在独立审查会话授权原会话修复五项审查问题，完成后再次只读核查。本地范围为回退重入
检查点、附属后台独立恢复、恢复服务安装路径、完整/核心就绪分离及安装清单遗漏，连带增加故障
回归和后台待恢复提示。保留原插件与数据库规则，无新合并、结果提交、发布号或生产操作。

推送前整体复查又发现渠道监控在待命期跳过后残留 `inFlight`。本地仅调整释放顺序并补真实
`fire` 的待命/恢复回归；随后补齐内容审核/邮件队列和有限后台子协程的交接排空、手动队列
测试收尾及 Windows 锁平台隔离，并按正常构建更新内嵌前端。业务规则、原插件及迁移不变；
该阶段尚未提交、推送或部署，验证结果及发布环境缺项见部署状态。

2026-10-23 本轮最终源码结果：合入前本项目 `main` 为
`cec05f31a744b43c33d5a315cca7eee9d682670e`；直接在已核对的 `main` 提交为
`8d8144e4c5bc996b16f2993984964069fff76802`，提交标题
`feat(deploy): add managed dual-instance handoff`。本次为本项目部署能力的本地开发，
没有新老板版或官方版来源提交，也没有声称同步某个上游新版本。
采用双实例共库交接、原插件暂停后切流再恢复和页面按钮；保留原插件包/签名/缓存、数据库迁移、
业务计费及个人产品规则，不分配正式发布序号或发布候选。独立审查与本地验证见部署状态；
Linux/amd64 正式镜像、原签名插件组合、真实计费和生产接入仍待验收。记录随本轮源码推送，
远端是否接收以 `origin/main` 核对为准，不将 Git 提交当作生产部署。

后续固定 `origin/main` 的 `f06a57de6ae4377919485e81811ca85ce3a35c76` 构建并于
2026-10-23 05:26:06（北京时间）完成首次生产双实例接入，镜像 ID 为
`sha256:800f0cd10ba07cf63e719c0cf09e3dc636518fb5a41574441713eb3a25e186e7`。
8 秒及 60 秒排空尝试均延后；用户随后只对本次明确允许最多 2 条请求中断，
用全新备份和独立任务切到蓝槽，结果 `ACCEPTED`。插件包、迁移和数据库/Redis 身份未变；
旧进程关闭超时及 Redis 并发槽告警、未测范围见[部署状态](deployment-state.md#f06a57d-首次双实例接入成功2026-10-23)。
没有因此分配正式发布序号、发布候选或声称页面按钮的下一次更新流程已验收。

**同日较早的单实例收敛（已被上述决定取代）：** 用户确认极简优先、接受短维护。已删除本轮未发布的双实例控制器、
适配器、监控/重启恢复、插件共享状态/缓存迁移、后台单活、配置冻结和被动退休协议；
插件源码及宿主插件生命周期恢复为本轮前状态。保留按钮与单实例准备/确认/失败恢复，
以及退出时等待计费等通用修复。下文双实例记录仅保留历史，不再是当前产品规则或上线前提。
精简后的新验证与当时剩余接入项见[部署状态](deployment-state.md#第二期按钮实现与隔离验证首次接入前的历史)。
本轮没有新上游合并、数据库迁移、结果提交、发布号、签名包或生产操作。

用户明确纠正第二期目标为点击按钮自动执行整套流程。本轮无新上游合并、无生产安装/切换，
结果仍在工作区，未编造提交或发布号；版本规则保持 `v<经核对的官方基线>+r17.<递增序号>`。

- 新增版本入口的受管部署弹窗、管理员固定动作接口、私有 Unix socket 控制器与独立准备任务，
  复用一期封存切换/条件恢复工具；旧二进制更新、回退及重启在受管模式由服务端阻断。
- 新增本项目 GitHub 候选清单（目前为空），固定完整 SHA、基线、版本和兼容审核；已知专项改动
  与未知现场不放行，准备完成后必须再次确认。没有绕过 TOTP、管理员鉴权、签名或兼容校验。
- 新增 internal 网络、零业务账号的可复用隔离验收，实际检查往返和依赖故障后生成回执。
  测试发现配置 API 包装及进程 UID 判断错误，修正并增加回归；历史制品真实验证通过且生产不变。
- Python 66 项、前端 49 项、Go 定向 race 回归通过；前端及后端测试不等于生产按钮完整演练。
  服务器历史制品测试、失败与成功目录及未测范围见[部署状态](deployment-state.md#第二期按钮实现与隔离验证首次接入前的历史)。

当前实现、安装边界及每次发布流程已回写原文档；保留此前终端整理和状态修正历史，不删除失败记录。
首次接入改变工具/挂载，须按专项安装；本轮没有将未提交代码推送、构建成正式候选或开启生产执行器。

用户随后批准修复并要求本地打开查看。本地追加分离成功发布回退记录、保留 socket 父目录及
崩溃遗留 socket 恢复、封存制品/验收的条件复用、Docker 构建 cgroup 限额和实际预算准入；
重复准备仍重新备份与确认。前端增加独立回退目标、折叠技术详情及不进入生产构建的本地模拟入口。
修复后 Python 79 项、前端 51 项、Go 定向 race、类型检查/lint/生产前端构建通过；
桌面/手机模拟全流程及本地真实 socket 进程重启通过。Linux 构建限额/挂载重连尚未验收，
本次未连接生产，没有新增提交、发布号、推送或安装；详细证据继续维护在同一部署状态章节。

用户随后授权同机双实例所需的插件并行与后台单活本地开发，并确认本机 Docker 验证；
并行期间限制相关管理配置变更，但不限制客户业务、充值、计费和紧急停用账号。
工作区新增插件 owner 生命周期/自动探针锁、宿主后台任务启动互斥及原生回归。
2026-10-21 续作增加共享 Cookie、持久策略 revision、跨进程探针预算、当前代次接管许可、
启动只核验模式及服务端相关配置 guard；插件全套 race、宿主定向及原有脚本 79 项通过。
专用本机 Colima 的非 root 双容器共享状态/退出接管通过，不包含完整应用、Nginx 或生产制品验收。
未新增上游合并、结果提交、发布号或签名制品；完整双实例尚未完成，更未部署。
详细进度继续维护在[原部署指南](merge-deploy-guide.md#双实例追加实施)，不把历史单实例验收移作双实例证据。

2026-10-22 本地续作（仍未提交、未发布、未连接生产）：

- 增加蓝绿持久状态机、配置冻结生命周期、独立监控步进与故障恢复；真实 Nginx/合成应用
  通过长 HTTP/SSE/WebSocket 切流、监控进程退出/重启及候选故障自动回切。修正 reload 过早确认，
  等待旧 worker 停止接新连接后再确认入口，长连接由测试明确释放。
- Cookie 共享状态改为 format 2 / 能力 v2，隔离同账号的凭据/目标/出口身份，避免旧模板清掉
  另一实例的新 Cookie；新增双容器身份隔离及合成转发回归。无来源的旧 KV 保留但拒绝就绪，
  首次迁移及降级对账尚未实现，不擅自清空状态；插件版本尚未重新分配或签名。
- 价格核验只读已有文件、后台更新单活，审计保留请求写入/单活清理；补齐安装入口及 TOTP
  随机密钥生成的备用启动保护。新真实后端夹具验证启动不改迁移/设置/配置/价格、依赖故障就绪
  超时与恢复，以及缺安装/密钥/空库拒绝；零业务账号、无签名插件，不代替业务验收。
- 本次插件全套与宿主定向 race、Python 95 项、前端定向 46 项通过。本地界面已支持双实例模拟，
  正式控制器仍是单实例，生产适配器/全局槽位锁/按钮接线、完整后台审计、签名制品和计费验收待完成。
- 随后按用户反馈优化部署弹窗的任务/候选层级和四步进度，本地预览复用实际版本按钮，
  不新增生产部署站点；前端 5 文件/58 项、类型检查及改动文件 ESLint 通过，桌面/手机深浅色复查通过。
  用户确认 Cookie Pin 来自 r17；现有签名流程及历史签发记录已核对，本轮未读取私钥或签发新包。
- 用户体验后增加上一版本身份展示和本地回退场景，修正回退区误显示新版号；沿用执行器现有
  回退资格，不开放历史版本任意降级。UI 统一复用项目组件和样式。前端 62 项、Python 96 项、
  Go 部署服务定向测试、类型检查、lint 及前端构建通过；桌面/手机模拟回退通过，未做新容器或生产验收。
- 随后继续本地执行器接线：控制器增加双实例模式固定、准备交接、持久任务占用和独立 monitor，
  同一安装的未收尾任务阻止复用槽位；缺生产适配器不会退回单实例。Python 111 项、前端
  11 文件/102 项、类型检查和 lint 通过；真实 Unix socket/Nginx/独立进程夹具验证控制器与监控
  重启、故障回切和长连接排空。夹具应用与准备记录为合成材料，未做真实签名/计费/整站按钮验收；
  新 systemd 模板未安装，默认仍为单实例，生产双实例适配器仍待实现。

- 请求尾部续作新增实际 HTTP/队列/部分异步任务的管理员诊断，明确不授权停机；修复队列
  关闭竞争、邮件收尾及延后时间戳回写。定向原生/race、现有用量计费与通知回归通过，真实
  双后端隔离启动/依赖测试复跑并增加未登录诊断 401。生产适配器、完整生产者清单/停机顺序、
  签名插件和计费端到端仍未完成；实现范围和证据继续维护在原指南，不冒充蓝绿整体验收。

没有新上游合并、数据库迁移文件、结果提交或生产身份变化；最新证据与未测项回写同一部署状态和指南。

2026-10-22 后续补充（本地未提交）：用户确认日常本体更新不捆绑插件自动升级；首次双实例
兼容仍保留，并批准停插件后完整归档旧临时 Cookie、从空缓存开始。新增离线摘要核对、完整
私有备份和生命周期锁；原生/跨进程及 Linux 容器回归通过，不修改原 KV 或保护记录。
新增协调实例的自然长连接等待、分阶段收尾、内容审计和消息清理生命周期及部分异步任务登记；
定向 race、相关内容审计/Live/订阅/支付/仪表盘回归通过。真实双后端夹具补充 TERM 后完整
清理及零退出码，控制器/Nginx 合成故障演练复跑通过，Python 111 项通过。
这些不补称此前已完成首次迁移，也不表示生产适配器、完整后台覆盖、正式签名插件与计费
验收已经完成；仍无新发布号、签名包、结果提交或生产部署。详细证据维护于原部署指南。

同日继续修正首次导入备份：过滤前归档完整原始 KV，迁移核验其摘要，避免遗漏过期条目。
补齐插件协调退休：先封闭入口并收尾，再核对完成回执和正常退出码；不走超时强杀，失败保留
进程和记录。原生插件全套 race、宿主定向 race 及 Linux 实际进程测试通过；真实后端双实例
启动/依赖/TERM 复跑约 40.5 秒。以上仍为本地未提交改动，不补称正式执行器或整站按钮已交付。

同日本地主机适配器续作（未提交、未发布）：新增固定 Docker/Nginx 适配器和真实代次校验，
接入受管准备、独立切流/回退与有回执的退休；私有记录和应用挂载分离，未完成资格拒绝准备。
修复运维错误日志、singleflight 与用量批次的退休等待、操作锁续租/并发槽清理和延迟释放锁；
本机真实后端故障演练及独立 PostgreSQL/Redis 仓储计费/用量 44 项通过，包含并发扣费去重。
已有仓储集成测试的 import 编译问题同时修复。正式签名插件验收分支已实现但未运行，完整
后台覆盖/切流计费/按钮端到端及首次安装/systemd/开机恢复仍未完成，不解除生产双实例阻断。
不新增上游合并、数据库迁移、结果提交、签名包或生产身份；实际验收数据继续维护于部署状态。

后续本地收尾：新增主机/Docker 代次识别与固定服务槽恢复、数据服务身份及健康前置校验、
监控 systemd 依赖修正和重启中断页面提示；补充真实网关流式请求在切换/回切期间的余额、
Key 额度与订阅计费检查，以及 TERM 与正常退出竞态的回执复核。生产首次安装和完整发布资格
仍未完成，没有提交、发布或切换。用户追加授权只读查询原服务器发布目录；已核对旧包发布者
标识与归档公钥，未定位签名私钥或签发路径，不生成替代密钥。范围、失败与验收证据见原部署记录。

## 第一期快速部署与就绪修复（2026-10-20）

用户确认同机短维护方案，授权以 `2c8d289cb8b13461979a79bc44a0f876bd70b9a0` 为基线，
将第一期实现提交、推送，隔离验收通过后直接切换。包含此前模型广场漏列修复，不包含新上游合并、
迁移、插件升级、双实例切流或正式 Release。结果提交均已推送 `origin/main`：

| 提交 | 范围 |
| --- | --- |
| `183ded81a8206d05ec4b9d4343b1f411ef348da6` | 固定制品构建、独立部署任务、排空/条件恢复、就绪检查及插件绝对状态路径 |
| `a9e060c41db036a81020ac1a7df99160fc957042` | 补齐隔离构建测试所需资料与测试替身路径，不加入运行镜像 |
| `5c28184c06c81253bebaabcc10e8c659fe78f621` | 底层依赖不响应取消时，限制 `/readyz` 响应时长且不累积后台检查 |

最终镜像通过 UID 1000 下原签名插件的相对/绝对目录、现有配置副本、RPC/Host HTTP 验证。
隔离 PostgreSQL 和 Redis 暂停时 `/readyz` 约 2.02 秒返回 503，恢复后重新就绪；插件暂停及恢复也通过。
真实 Docker/Nginx/systemd 验证成功部署、正常回退、忙请求延后、主任务强制中断后恢复及重复部署。
本地部署工具 40 项单测、就绪/插件/关闭定向 race、最终构建中的内嵌后端测试通过。

前期失败包括构建测试环境缺资料、旧候选就绪 Ping 挂起、隔离环境未持久保存加密密钥，以及
模拟调用方使用临时 systemd unit 导致停止后定义消失；分别修正后重新验证，没有操作生产数据来注入故障。
生产准备脚本曾误将版本输出的当前日志时间当成程序变化，已改为核对完整提交、镜像及程序摘要。
失败证据保留，不将旧候选测试冒充最终镜像验收。生产制品、实际切换及未测边界见[部署状态](deployment-state.md)。

北京时间 06:00:36 启动正式独立任务，8 秒内仍有 1 个用户在途请求和 1 条连接，故未停止旧应用；
06:00:52 状态 `DEFERRED`，入口和两套直连账号管理服务恢复。主站维护采样约 9–10 秒，
原应用、数据库/Redis 启动时间、迁移与插件不变。最终镜像已准备好，但本次没有成功部署。

用户随后明确继续切换，复核不变的制品与隔离证据、重新备份和封存。06:16:50 启动独立任务
`sub2api-fast-ff7e82be1176e09a.service`，排空后仅替换应用，06:17:00 结果 `ACCEPTED`；
公网维护采样约 4 秒，两套账号管理服务恢复。运行镜像
`sha256:2dce78401ec6fdeef2eb226a014de0b570a92c13628b07be4a3f088318e97b0e`，程序文件 SHA-256
`da44de93cf3d6699101c9edff431e236658d4fd7b968b9fde4505573ba064f5b`，源码仍是 `5c28184c0`。
185 个资源、本机及公网就绪/健康/鉴权检查通过；两个正式域名均返回 16 个分组、289 个模型条目
（含跨组及别名）。数据库/Redis 的 ID 与启动时间、334 条迁移、插件包/配置/绑定不变。
没有正式 Release、新上游合并、收费调用或生产压测；本条后续文档提交不改变部署程序身份。

## 模型广场按分组过滤（已部署；后续精简未部署）

2026-10-20，用户指出漏列修复又带入未上架模型，明确“分组里面能获取到的模型就展示，
获取不到就不展示”，并授权实施；完成后进一步授权合入主分支并推送。
修改原已位于本地 `main`，核对远端与提交前本地一致后直接提交，无额外合并提交或新上游合并。

| 对象 | 固定值 |
| --- | --- |
| 提交前本项目 / 远端 main | `65b647b234f788eb48836d34f950959d21ffc112` |
| 过滤修复与产品规则提交 | `ea55196deec3996005ff201a69fd7c0507e4e05f` |
| 推送目标 | `origin/main`，`https://github.com/jzg-lab/sub2api-r3-fix` |
| 本条记录 | 随后独立文档提交 `083053ab2fe0d501c6f3206fdd1d4ae081bdc0a8`；合入时未部署，后续发布见下文 |

其他任务的 OpenAI 出口规划及部署核验文档修改留在工作区，未混入本轮提交。

模型候选收紧为该组账号已保存且生效的具体模型、已启用分组白名单的具体名称及渠道精确别名；
均需由该分组启用且允许调度的账号支持。价格目录、内置默认列表、自动注入别名、同步能力
元数据与通配模式不再单独生成条目。渠道/分组价格卡必须先通过同一供给检查，空分组隐藏；
保留账号退役、平台隔离、分组/渠道限制、临时限流时的卡片及原计费解析链。
本轮没有修改前端、实际调用准入、数据库迁移、依赖或生产配置。

验证：后端服务及 handler 共 49 个顶层定向回归、56 项含子用例通过 race 检查；带 embed 的
后端构建、格式与差异检查通过。价格/币种、倍率、白名单、可见性、错误处理及保存后刷新回归保留。
使用前次只读取得的账号模型配置在本地回放：16 个分组、160 个分组内模型条目、80 个不同名称，
已配置的 GPT 6.1、Claude 5.5、Kimi、MiniMax 与 Grok 均保留；同一账号快照的前次回放为
209 个不同名称，多出的默认目录及自动别名不再展示。现有 OAuth 退役规则仍排除相应账号的
GPT 5.5，未为追求数量放开；有历史用量但当前组未配置的模型不从用量记录恢复。

此回放不含生产渠道/分组覆盖价和完整配置，不把 160/80 当作部署后准确条目数或价格验收；
没有重新读取实时生产配置、调用收费上游、运行浏览器验收或生产压测，生产仍以部署状态记录为准。

后续用户明确“确认直接上线”，按 `083053ab2fe0d501c6f3206fdd1d4ae081bdc0a8` 固定构建，
没有跟随准备期间继续前移的 `main`。本次独立归档的定向 race 回归共 50 个顶层测试、57 项含
子用例通过，最终镜像内嵌后端测试及隔离插件路径、数据库/Redis 就绪失败和新旧宿主往返通过。
06:58:50 独立任务 `ACCEPTED`，维护采样约 3.9 秒；公网实际返回 16 个分组、160 个条目、
80 个名称、充值倍率 10，数据服务未重启，迁移/插件/业务配置不变，两套直连后台恢复。
补充逐条比对发现 `claude-sonnet-4-6-thinking` 长上下文参考价偶发负数及阶梯波动；本地最小
用例复现了未修改的共享价格系列匹配和阶梯计算问题，实际扣费影响未核实。未顺带修改或发布
修复，不能将部署状态 `ACCEPTED` 解释为这项业务检查通过；证据与回退边界见部署状态。

随后用户要求检查冗余并提高效率，验证后明确授权合入主分支并推送。本轮精简提交前本地及远端均为
`083053ab2fe0d501c6f3206fdd1d4ae081bdc0a8`；直接在 `main` 提交
`b3c33601e23e93890354b3af00f17b17a6ec5b05`，推送目标仍为 `origin/main`，本条为随后独立
文档提交；本轮没有部署。其他任务的文档改动继续保留在工作区。
同组同平台同模型已有合格供应账号时，跳过其他账号的
重复映射/支持检查；没有成功记录时继续尝试后续账号。移除账号名单的重复排序、分组顺序数组，
合并分组初始化遍历；候选、价格优先级、限制与实时刷新规则保持。

本地 Apple M4 / Go 1.27.2，`BenchmarkModelPlazaSharedAccountModels` 使用 40 个模型、2 个
分组，改前/改后各跑 3 次 `-benchtime=1s -benchmem`，取中位数：

| 场景 | 改前耗时 → 改后耗时 | 每次分配字节 | 每次分配次数 |
| --- | --- | --- | --- |
| 1 个供应账号 | 187,778 → 194,137 ns | 448,624 → 444,680 | 897 → 889 |
| 200 个账号重复供应 | 32,482,316 → 1,378,050 ns | 78,849,895 → 1,899,769 | 132,834 → 3,874 |

重复供应场景耗时减少约 95.8%、分配字节减少约 97.6%；单账号本次测量约慢 3.4%，没有观察到
耗时收益。基准使用内存仓储且未接完整计费服务，不包含数据库、网络、浏览器或并发压力，
不能据此声称全站提速。新增多账号先失败后成功及顺序反转回归，50 个顶层定向测试、57 项
含子用例通过 race 检查；带 embed 后端构建、格式和差异检查通过。没有扩大到全仓重构。

## 模型广场模型漏列修复（2026-10-20）

用户确认修复并授权合入主分支、推送。本轮为本地缺陷修复，不涉及上游版本更新；
改动已在 `main`，无需额外合并提交。提交前本地与远端均为
`aa88b32a84db4f1eb5829d2b8312154d7afe1ebb`，修复提交为
`eda54f65e354732b81ce573cdf53e3eca6f9258b`，推送目标为 `origin/main`。

模型来源补齐账号映射、内置模型目录、已同步账号元数据及分组价格卡；无渠道分组也展示。
覆盖 GPT、Claude、Kimi、MiniMax、Grok 等已配置平台，保留账号支持范围、白名单、平台隔离、
专属分组可见性与现有计费解析。临时限流不移除价格卡，后台配置仍由下一次轮询读取。
没有新增迁移、依赖、前端变更或生产配置调整。

验证：仅包含本轮暂存改动的独立源码快照通过 50 个后端顶层定向回归（含 7 个新增测试、
子用例与 race 检查）及带 embed 的后端构建，Wire 已生成；Kimi/MiniMax/Grok 枚举与价格
断言已纳入测试。此前线上只读模型配置本地回放覆盖 16 个普通分组，补齐已确认漏列的
33 个模型标识（含别名）。未执行收费上游调用、生产压测或部署。

其他任务的部署工具、就绪检查、插件路径及运维记录改动继续留在工作区，未混入本轮提交。
本条为随后文档提交，不改变上述修复提交身份。

后续发布：该修复已随 `5c28184c06c81253bebaabcc10e8c659fe78f621` 于 2026-10-20 06:17:00
上线。公网只读接口已出现 Kimi、MiniMax、Grok 等漏列项目，不将目录显示等同于真实上游调用验收。

## 模型广场与实时价格（2026-10-20）

用户确认本地预览后，授权将本次修改合入主分支并上传。改动原已位于本地 `main`，
远端核对与修改前提交一致，因此直接在 `main` 提交，没有额外合并提交或外部版本更新。

| 对象 | 固定值 |
| --- | --- |
| 修改前本项目 / 远端 main | `aa69919e2cc403336e5c60391e4a0df94f869a92` |
| 实现与配套内嵌前端提交 | `777007e8c2d964230a152d66c2bb8ba952fc1ad2` |
| 推送目标 | `origin/main`，`https://github.com/jzg-lab/sub2api-r3-fix` |
| 来源与方式 | 本地需求实现，直接提交主分支；本条为随后独立文档提交 |

交付：右上角入口进入独立模型广场；供应商图标筛选位于分组上方；卡片/列表、搜索及详情；
同源计费价格、后台充值倍率、每 3 秒条件刷新和过期提示；CNY 售价由站内扣费额除以充值倍率，
USD 售价再除以固定汇率 6.70；原价开关直接替换成官方 USD 或乘以 6.70 的 CNY 参考价，
Token 单位固定 1M。监控复用现有分组模型权限和数据，补充首字后平均 TPS。
保留原计费及权限规则；没有数据库迁移、依赖或生产配置修改。

验证：开发期间前端全量 335 文件/2693 项通过，随后接口定向 7 文件/49 项通过；
最后币种、原价与筛选修订后的目录交互 9 项、页面刷新 3 项通过，类型检查、定向 lint 和
前端构建通过。后端价格/倍率/阶梯/权限/ETag/TPS 定向回归通过；提交前重新生成 Wire，
配套内嵌资源测试、入口及依赖资源完整性检查、`go build -tags=embed` 和差异检查通过。

用户查看的是带明确示例标记的本地预览；示例服务器和数据未进入生产源码或内嵌制品。
实现交付阶段未执行自动浏览器实屏验收、真实数据库联调、生产充值比例核验、压力测试及部署。
当时授权范围为主分支提交与推送，后续部署与只读生产验收单列如下；未测边界不因上线自动消失。

2026-10-20 用户随后授权部署 `aa88b32a84db4f1eb5829d2b8312154d7afe1ebb`，并在准备期间要求
**正式切换前停住，等待下一步指令**。已从固定源码构建候选应用与原信任签名的 Cookie Pin
0.3.20，完成本轮定向回归、macOS/Linux 插件集成验证及生产库备份；准备中的独立切换任务不随
聊天断开而中止。准备阶段线上仍为 `68e392429` 配套插件 0.3.12，尚未进入维护或切换。
候选身份、备份、配套升级与回退限制及执行入口见[部署状态](deployment-state.md)。
本次没有新增合并、正式 Release 或生产迁移；部署准备记录不改写前述实现提交身份。

用户随后明确授权开始切换。北京时间 02:59:17 启动独立任务，02:59:20 进入维护；
旧应用停机时仍有绕过 Nginx 的本机批量探测请求，触发超时保护。03:01:25 已恢复旧镜像
和可信、健康的 0.3.12 插件及公网接入，结果 `ROLLED_BACK`。新镜像未启动、0.3.20 未上传；
数据容器、配置和 334 条历史迁移复核不变。已定位 `account-manager.service` 为本机调用方，
用户随后允许临时暂停该独立服务再重试。第二次于 03:17:53 启动，正常排空并启动新宿主，
但 0.3.20 插件因相对状态目录不满足绝对路径要求而启用失败；03:18:47 回退并自动恢复账号
管理服务，当时仍未上线 `aa88b32a8`。用户已进一步同意仅在部署镜像设置
`PLUGINS_DATA_DIR=/app/data/plugins`，验证后重试；程序完整 SHA 不变。
完整失败与回退证据见[部署状态](deployment-state.md)，不改写原实现和合并历史。

第三次使用路径修正镜像，本机验收通过后因公网验收客户端 403 和回退编排顺序问题保留维护。
修正并通过 68 项运维适配器/替换测试后，独立恢复任务于 03:57:32 完成最终验收和入口恢复，
账号管理服务自动恢复。最终镜像 `sub2api:model-plaza-aa88b32a8-pathfix`，身份
`sha256:ac77f80ad11724f77437842e764d2194dbc9c372ee4a03769f36511665d05722`；程序文件 SHA-256
`75b1e1690cf2732783b2cf56fdce80068f1e016a70c94ba2d82b14d0b7558107`，源码仍是上述固定 SHA。
185 个资源、模型广场只读 API/ETag、管理员鉴权、签名插件和内外网正常 TLS 验收通过；
数据库/Redis 未重启，334 条历史迁移不变，未发起收费模型测试或真实充值交易。
没有新合并、标签或正式 Release；本轮部署包含该 SHA 之前已合入的更新，不把此前来源的部分
移植改写为完整上游同步。完整尝试记录、配套回退限制和未测项保留在原部署文档。

## 老板 e3cad515 整合（2026-10-19）

| 对象 | 固定值 |
| --- | --- |
| 用户指定来源 | https://github.com/jzg-lab/sub2api-r3-duokai/branches |
| 选定分支及提交 | `research-boss/main` → `e3cad515d5171ffc2e16eb725fa07f98352adec1` |
| 来源提交时间 | 2026-10-18 08:10:40 +0800 |
| 前次老板基线 | `1f7d36c60f361c93c828cec2a1516f11e852608f`（r17bm） |
| 本项目合并前 | `ea40183038b1d9c2e713879e7dcfb9fbb9dc52d4` |
| 实施分支 | `codex/upstream-e3cad515-20261019` |
| 结果提交 | `daf9b97b49d13bc3709b64322dbd1dd7f5819043`（代码与内嵌前端） |

用户明确：不强制原 IP，只移植身份隔离与安全校验；冲突保留本地；纳入此前没有的
Mihomo 下层排序/启动策略工具并保留配置。本轮为按真实上游增量逐项适配，不是整树覆盖或
将整个老板版本标为无差异合入；来源 VERSION 文件仍为 `0.3.0+r17bi`，不据此推断目标版本。

已采用：身份/窗口隔离、同账号重登录、WS continuation 归属与备用池权限、Cookie Pin 0.3.20
及宿主 HTTP/探针许可和终态持久结算、用量后禁止重放、连接池/上传超时和并发启动隔离、
Codex simple mode 目录与 null tiers/ETag、限流标签截止时间、环境审计界面及新增运维工具。

保留/不采用：历史登录 IP/固定出口/地理时区强制规则不采用；本地直连、TOTP 持久化接口、
普通导入即启用、5/2 默认、正确低 token 与模糊答案中性、手动终止/人工暂停/原子毕业、
质量范围、模型白名单/固定排序与共用缓存、GPT-6.1 Sol 500k/元数据、智能路由计费、首输出和
TPS 继续保留。没有改历史迁移、依赖或生产配置；发布配置对齐插件源码版本，但未生成签名发布包。

整合过程中发现初始移植覆盖了部分本地模型、探针、OAuth、首输出与插件暂停逻辑；已按原源码和
本地回归恢复，再叠加真正新增改动。最终回归另发现两类既有测试问题：探针随机顺延断言
漏掉 67 分 1 秒至 67 分 30 秒的合法区间，以及 PostgreSQL 测试仍要求历史出口永久锁定。
已修正时间边界，并按现有代理行为验证：历史出口可编辑，历史账号记录保留，正在使用的代理
仍由管理接口拒绝删除；没有为通过测试修改这些生产规则。浏览器发布清单已去掉未采用模块的引用。
既有 2026-10-18 三份未提交部署/合并文档完整保留；本轮无推送或部署操作。

2026-10-19，结果提交已从 `ea40183038b1d9c2e713879e7dcfb9fbb9dc52d4` 快进合入本地 `main`。
本条提交号和合并事实由后续纯文档提交记录，不改变程序身份；尚未推送、发布或部署。
后续老板增量以固定来源 `e3cad515d5171ffc2e16eb725fa07f98352adec1` 为比较基线，
仍须逐项保护本轮明确保留的差异，不能据此认定本地与老板整树一致。

### 本次验证

本轮最终验证已通过：

- 后端 `go test ./... -timeout 300s` 和 `go test -tags=unit ./... -timeout 300s` 全量复跑。

- Cookie Pin 插件 `go test ./... -timeout 120s`。
- 前端 lint、typecheck、333 文件/2685 用例及生产构建；有既有大分包提示。
- 授权浏览器 Python 22 项、Node 10 项；Mihomo/启动策略 Node 14 项、Python 8 项。
- service/handler 定向 `-race`、内嵌前端测试和 `CGO_ENABLED=0 go build -tags=embed`。
- 临时隔离 PostgreSQL 17.11 上的 repository 回归：635 个顶层测试通过，3 个按条件跳过。
  未使用生产 DSN，测试实例只监听独立 Unix socket，结束后已关闭。
- 浏览器 manifest 所列文件存在、历史迁移及依赖未改、原三份未提交文档完整保留、`git diff --check`。

PostgreSQL 跳过项是生产数据克隆、生产结构克隆及专用 TLS 重现用例；未执行独立 Redis/integration
标签测试、真实供应商 OAuth、生产请求/故障注入、生产数据库迁移、签名发布或部署验收。
本地通过不能代替上述环境验收。

### 本轮追加对齐（已授权实施）

初次整合后用户修改了上述判分与 OAuth 缓存取舍，并明确要求方案落定后直接修改。
本次仍以 `e3cad515d5171ffc2e16eb725fa07f98352adec1` 为来源，
本项目修改前为 `048c2b02e2ba1b43f3447f208d56c5d35f314410`，不跟随浮动分支更新。
上方首次整合记录保留为历史事实；本段及当前产品规则覆盖其已修订选择。

确定方案：

1. 宿主和 Cookie Pin 判分完整采用固定来源，删除本地最终答案解析及附加答题格式要求；
   恢复低 token 嫌疑、快速复检/两次证据及插件失败语义。传输无结论仍不投票。
2. OAuth 模型清单直接请求上游并透传条件请求，保留任务恢复、认证错误处理及 null tiers 规范化；
   API Key 缓存与兼容、公共权限/白名单和模型元数据保持。
3. 验证 OAuth r17 调度与 API Key 本地调度分流；保留客户套餐路由、人工暂停、手动终止、
   原子毕业、质量范围及不强制原 IP 的直连例外。没有必要不重写已有实现。
4. 运维工具是脚本，已随首次整合纳入源码；本次不激活生产配置。

已按上述方案完成：宿主判分谓词、状态转移、响应匹配和插件判分与固定来源逐项核对一致。
OAuth 取消额外缓存同时覆盖 Codex 清单与普通 `/v1/models`；API Key 缓存、两类账号的公共过滤
及 OAuth 任务恢复/认证错误处理保留。调度分流原已存在，本次核查源码及回归，没有重写调度器。
历史可空答案记录及迁移 checksum 不变；不为移除旧解析器清理或改写历史记录。

本次验证（针对追加修改重新执行）：

- 后端 `go test -json ./... -timeout 300s`：7641 个顶层测试通过，24 个按原条件跳过。
- 后端 `go test -tags=unit -json ./... -timeout 300s`：12565 个顶层测试通过，25 个按原条件跳过。
- 两套后端测试均接入临时隔离 PostgreSQL 17.11；repository 各 635 个顶层测试通过、3 个跳过，
  包括错误答案/传输无结论的存储与原子毕业回归。仅使用独立 Unix socket，测试结束已关闭实例。
- Cookie Pin `go test ./... -timeout 120s` 全包通过，包括低 token 失败、截断指纹中性、全文数字判分
  及暂停/迟到结果保护。宿主 OAuth 条件请求/新鲜数据/错误传播、API Key 缓存及调度分流回归通过。
- 最初后端全量暴露一条仍期望低 token 中性的代理结果分类测试；按固定来源恢复预期后，
  上述普通版及 unit 全量复跑均通过，没有为通过测试改变已确认产品规则。
- `git diff --check`、Go 格式检查通过；前端、依赖、历史迁移及生产配置未改。

最终日志：`/private/tmp/sub2api-alignment-backend-verified.jsonl`、
`/private/tmp/sub2api-alignment-unit.jsonl`、`/private/tmp/sub2api-alignment-plugin.log`。
跳过项包括生产库克隆、专用 TLS 重现、真实 API/抓包、Redis/审计库及插件进程集成等原条件用例；
本轮未执行真实供应商、生产迁移、部署/发布验收或前端重建，也未额外跑 race/integration 标签。
保留已确认的全文数字误判可能；OAuth 取消缓存会增加上游模型目录请求数，并直接反映上游故障。

代码及规则已提交到本地 `main`：`62c3d05339f858e60561da90ac0994aaa79811f7`，
父提交为上述 `048c2b02e2ba1b43f3447f208d56c5d35f314410`。
本条提交号由后续纯文档提交记录，不改变程序身份；未推送、发布或部署。


2026-10-19，用户追加授权合入主分支并推送。核对改动已在本地 `main`，远端没有新增分叉，
已将本轮四个提交快进推送至 GitHub `origin/main`：
`ea40183038b1d9c2e713879e7dcfb9fbb9dc52d4` → `d011e11ae5b7753a542ab2dc027281c6d6d3b6d9`。
`git ls-remote origin refs/heads/main` 已核实远端完整 SHA 与本地一致；程序结果仍为
`62c3d05339f858e60561da90ac0994aaa79811f7`，后续仅补充文档。本次没有部署或发布操作。

## 官方 v0.2.17 整合（2026-10-17，本地实施）

用户指定 [官方 v0.2.17 release](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.17)，
并明确要求无冲突项直接移植、出现行为取舍时询问。用户逐项确认了 GPT-5.5 退役、退款待定额度冻结、
筛选布局、Gemini 3.6 Flash 优惠、GPT-6.1 Sol 长上下文例外、Vertex 共享容量 429 及 Antigravity UA。
用户随后授权将结果提交、快进合入本地 `main` 并推送 GitHub；不包含部署或正式制品发布。

| 对象 | 固定值 |
| --- | --- |
| 指定 release | `v0.2.17` |
| Tag 对象 | `6d6c4e701a463dcf83c261e8428e93423d6c0b3e` |
| Release 实际提交 | `060d0160417782cd962a0c7f460f6cd4565d4916` |
| 本地合并前提交 | `23465445dade2e17bec3277fb95afde76e0b96b0` |
| 实施分支 | `codex/integrate-official-v0.2.17` |
| 整合结果提交 | `98d6cb09b22dec991296b0d69b2bf46acfb4c143` |

本地与官方源码无共同祖先。此次按行为选择性移植，不是 Git 历史整树 merge，也不代表已逐路径采用官方所有改动。
实现保留本地路由、调度、冷却、账号身份绑定、Cookie Pin 等明确规则。已新增迁移 261–264，未覆盖旧迁移。
Gemini 3.7/3.8 与 4 Argon 默认映射随目标版补齐；Antigravity 默认出站 UA 改为
`antigravity/hub/2.23.0 windows/amd64`，设置覆盖仍有效。GPT-6.1 Sol 的本地离线描述符保留既有
500k context 默认；从来源带入的 272k 测试预期已对齐到本地行为。

本轮本地验证已完成：`go test ./...`、`go test -tags=unit ./...`、前端 lint/typecheck、前端全量测试
（328 个文件、2645 项）、`make generate`、前端生产构建、`go test -tags embed ./internal/web`
及 `git diff --check` 均通过。生产供应商/支付调用、数据库迁移执行、浏览器人工验收、远端 CI 和正式制品发布均未执行。
2026-10-17，整合结果已从合并前提交快进合入本地 `main`，无冲突；随后已推送
到 GitHub `origin/main`，远端成功从 `23465445` 更新到整合提交 `98d6cb09`。该整合结果随后随 4c437736348a39c0ff1576d8164a5a5a8a85f988 一并部署，实际生产结果见下节。

## 4c437736 健康评分修复与生产部署（2026-10-18）

用户已明确授权将整合结果和健康评分修复部署上线。4c437736348a39c0ff1576d8164a5a5a8a85f988
基于已推送的 98d6cb09b22dec991296b0d69b2bf46acfb4c143，修正渠道健康评分：统计区间有请求时
按既有错误率、TTFT 和缓存阈值计算绿/黄/红，无请求时保持未知状态；同时保留设置页和时间线的
对应行为。没有改动计费、路由或连接池规则。

本地相关前端测试 9 项通过；服务器用容器化 Go 定向测试通过。以固定提交构建 amd64 镜像
sub2api:channel-first-health-4c4377363，身份
sha256:9e025d242ea4945062769324accb8612e285287f7cc314aeb6ff33161b0a847e，运行二进制
SHA-256 为 37780346a514c4dc2aecb3a2b8636968b951e63953dc2c6d75ddf987a24c872a。沿用线上
Alpine 3.23.6、Node 24.18.1、Python 3.12.15 和 Chromium 149.0.7827.53。

北京时间 03:41:42 持锁进入维护，排空后正常停止并只重建应用；03:41:54 验收通过，公网入口恢复。
PostgreSQL、Redis、Compose、业务配置和容器身份保持不变。启动自动执行新增迁移 261–264，
数据库从 330 条迁移记录增至 334 条，历史 checksum 保持；新增 SQL 为前向结构变更，没有删除
既有表或业务行。部署前 PostgreSQL 备份为 2,896,648,347 字节，SHA-256 为
c98a8a3263d2b5858205e1af7fa0eae5503a2b06a17366d60ef5b1b01b21391b，并通过 pg_restore --list
校验。公网/本地健康、管理员鉴权和 Cookie Pin 插件均通过。

证据与回退材料保存在 /opt/sub2api-backups/releases/channel-first-health-20261018-4c4377363/；
回退只恢复上一应用镜像 sub2api:key-smart-default-609f8b23c，不使用旧整库覆盖新业务数据。
本轮未发送收费模型请求，未做真实供应商故障注入、压力测试或五次重连演练。

| 新迁移 | checksum（SHA-256，按去除首尾空白后的 SQL 内容） |
| --- | --- |
| 261_group_i18n.sql | e81c6818cc806bc54365c993f4cec1634f16a311451faf5cb1a875a1358774cd |
| 262_gemini_cached_contents.sql | 2d345cff5c64b01e705f04ec972e5d5ec3d618fe71dc7d45bc80fdd38c6a89d5 |
| 263_gemini_cached_contents_channel_usage.sql | 9072cb37752a23c3a29cc0330a69837f09c5102375ee053d7bccf14634d3da29 |
| 264_gemini_cached_contents_mutation_lease.sql | 75434a7beeb8aad09b3339708ed520604d153e99c7fe680a376e8c958aadb1e8 |

## 68e392429 渠道健康时间线修正与生产部署（2026-10-18）

用户授权将固定提交 `68e39242903f00678dc847e8c26910b82d331716` 直接部署到 `account-manager`，并要求不做演练。该提交是 4c437736 的后继，主要修改渠道健康时间线前端展示、格式化逻辑、翻译、测试和文档；未改后端、依赖或 Docker 配置，没有新增数据库迁移。

前端相关 Vitest 19 项、类型检查、生产构建和 ESLint 通过。Linux amd64 镜像为 `sub2api:channel-health-timeline-68e392429`，镜像摘要 `sha256:8f40d27b1df15cab613336cb930e4bae52f2b3679cd41241dd5579fea29cf251`，运行二进制 SHA-256 `c2f9d4abe1c730619396b51a7beefa35e33fcecb71b89fe71faa0052535374d3`；沿用线上旧镜像运行环境。

北京时间 06:03:49 切换，06:03:57 验收通过并恢复公网接入。切换前 PostgreSQL 备份为 `/opt/sub2api-backups/releases/channel-timeline-20261018-68e392429/postgres-before.dump`，大小 2,895,221,343 字节，SHA-256 `d130871e0202a55f029905f4f95ca0398e7737cb1558006e04355f8da9d538c7`，`pg_restore --list` 可读。部署前后迁移记录均为 334 条，文件名与 checksum 未变；PostgreSQL、Redis 容器 ID、Compose、业务配置和连接池不变，只重建应用容器。

健康及公网 `/health` 返回 200，管理员接口仍鉴权，Cookie Pin 健康，维护标记关闭；应用本机核对 296 个构建资源，公网核对入口及 6 个时间线 JS/CSS 资源摘要一致。从外部默认 TLS 校验的 HTTPS 健康检查也通过。之前的切换尝试因停机/公网验收脚本判断失败而自动恢复旧镜像；修正服务器本机 HTTPS 检查的证书参数后最终通过。未做压力测试、供应商故障注入、重连演练或收费模型请求。

直接回退镜像为 `sub2api:channel-first-health-4c4377363`（`sha256:9e025d242ea4945062769324accb8612e285287f7cc314aeb6ff33161b0a847e`），只回退应用，不恢复旧整库。证据和脚本保存在服务器 `/opt/sub2api-backups/releases/channel-timeline-20261018-68e392429/`。

## 新建密钥默认智能路由（2026-10-13）

用户追加要求新建 Key 时默认勾选智能路由。在主分支
`4a691cf39b41b56f30b9da20b47498d3e6eb35ae` 上修改新建表单初始化及关闭后的重置默认值，
允许手动取消，候选组仍手动选择；编辑已有 Key 按已保存配置回填。
不变更后端接口默认值、已有密钥、调度或计费规则。
用户随后明确授权合入主分支并推送。实现、测试、文档及内嵌前端资源已提交在 `main`：
`3e99f2ef2acba114e56b8408c9d5901768be58df`，并通过普通 `git push origin main`
推送至 GitHub；远端由上述实施前提交快进，无合并冲突。随后已在 `account-manager` 按最小变更方式部署，未核验远端 CI。
验证：Key 页面及创建组件共 22 项测试通过，覆盖默认勾选、取消、编辑回填、再次新建及候选提交；
修改文件 ESLint、前端类型检查/生产构建、`go test -tags embed ./internal/web` 通过。
未执行浏览器人工验收；构建仍提示已有大分包及 Browserslist 数据过期。

## 官方 v0.2.15 整合（2026-10-12 适配，2026-10-13 合入本地 main）

用户提供官方 releases 页面，要求核实此前是否为官方“2.8”、检查冲突和保留项，
先沟通并写计划；随后明确选择 **v0.2.15 为本轮方案目标**。
用户最终明确“OK，没问题的话就开始合并”，授权按最终清单本地移植、追加兼容迁移、
执行隔离测试及维护文档；不包含提交推送、正式发布或生产部署。
2026-10-13 用户追加授权将本轮适配提交并合入本地 `main`；未授权推送或部署。
同时再次确认用量表 TPS 保持扣除首字等待的口径；运维“全程输出速率”沿用此前选择。
随后用户明确要求运维也统一从首个 token 起算，覆盖上述运维选择，见下方追加修订。
实施分支 `codex/integrate-official-v0.2.15`，实施前 HEAD 为
`f61819a8565b569bd3885d98556ca2abfcfed870`；保留四份既有未提交文档修改。
下方研究阶段的验证记录保留其历史含义，实施进展在本节更新。

### 本地实施结果

按已确认范围选择性移植官方功能及最终修复，并适配本地行为；不是 Git 历史上的整树 merge，
不声明整个官方版本无差异同步。初次适配验收时尚未提交；2026-10-13 已提交为
`64bda45c3e53d18810b0f300aff4e7ec48dd1d0c` 并快进合入本地 `main`，没有本轮发布制品。
原四份未提交文档修改保留。下方合并前研究与计划保留历史语境，当前结果以本节为准。

| 批次 | 实际采用与适配 | 验证与边界 |
| --- | --- | --- |
| 安全、初始化、Key 限制 | `d1aac6b98989b79d66c0f52bd18dc8c3142e7601` 易支付修复；`b1ce3c6d59f29bcddd5e87fbe6408cb7a72346a6` 验证码原子计数、重置令牌哈希及一次消费；`cf19f30d26bfb5da2d26844fd41e9f6f2d4d8341` 匿名支付查询限流；`9ecb3408223bbfc6a2fde9f60b7ddd24d622a8ab` 及最终默认值修正，Key 未删除上限 200、固定小时创建 60，各配置 0 独立禁用限制；初始化保留 Redis deadline | 安全、setup、service/repository/routes 回归通过；未调用真实支付。旧明文重置链接升级后需重新申请 |
| 依赖与生成 | Go 1.27.2、官方适用依赖与 Axios/Vue 安全更新；保留 pnpm 11.21.0、SheetJS 0.20.3、本地 overrides，三个 CI 工作流统一 pnpm；Ent/Wire 按本地最终 schema/providers 重建 | 前端全量测试/lint/typecheck/build、宿主构建、内嵌 Web 测试通过；未执行远端 CI、镜像构建或正式打包 |
| 模型准入、目录与别名 | `1e28ef59423f121761fd0b7bb95e2fac03ebe823`、`cff3f89850738e3504e35b01c9b4028d62b65a01`、`cb31033972023e596d1f16f6fd944b3ca09a6478`、`71e97d1353a1cdb788c82a0e8b9020e4e1e0e614` 及目标最终修复；HTTP 每候选、WS 每轮按客户端公开模型准入，鉴权快照 v24；Composite 别名在候选内解析，保留账号归属；远程目录按账号/URL 隔离、固定排序但不绕过健康保护 | 模型列表/调用/鉴权缓存、智能路由、Composite WS、共享能力、代理与冷却回归通过；OpenAI/OpenCode 官方域名补全与相似恶意域名拒绝有测试 |
| 计费、预占、额度 | `c2d5bbd93edfb3a14f7da28d2e62c9216f0bbc86` 删除 Key 后继续其他结算；`43f88c99aa3efea40eb76fb55b48ae88a9f5dc13`、`52c123e6f4a71effe970d7505b1dc66e03ecfce4`、`652a7d74f924e19d0d3f5671b5a5ca72a812c13d`、`b886fb8edb9a9b889570616d3238cc9f280b4667` 预占；每次尝试释放/移交并按实际套餐估价，无法估价默认放行；充值活动及折扣、赠金不计返利、清空全部平台限额后重设从零 | 24 组真实本地 HTTP 转发/计费组合通过，余额路径接真实预占缓存，覆盖失败释放、备用倍率和唯一结算；旧额度快照由 quota_id 隔离，真实 PostgreSQL 验证清空重建后不能恢复旧用量 |
| WS 逐轮与恢复 | `73381fc9c7648dac3eed2f3f900a97ad225c86ff`、`b6a157c19c5741aa8b7b06f14e1db2b8270a7311` 逐轮刷新实际客户套餐价格和图片输入；`0e08c3999` 加密内容会话谱系、`ca9b4d73f` 不可变重放数据共享、`13fcfc0f3` Composite WS 别名，配套账号归属修复 | 保留客户公开模型、备用计费套餐、完整有序工具历史、原子响应归属；只收到心跳可换线，实际输出后不重放，耗尽后恰有终态错误；HTTP/Bridge/WS 定向、组合及相关 race 通过 |
| 新平台及前置能力 | 目标版 TypeSafe System One、Command Code `e2939cd8fa724741fb555712e3ad1d9ce9bb5cf9`、Cline `874871a25a1441399d1cc416ded79c564897671f`；补齐 MiniMax/OpenCode 前置，统一平台清单、账号表单/导入/配额/组合路由/计费/监控约束 | 平台协议矩阵、表单及数据库校验通过；无真实供应商验收；保留本地默认 5/2、影子账号/救治字段 |
| 协议、模型及价格 | 工具选择/参数/拒绝/thinking signature、终态内容、PDF、负索引、缓存 TTL、独立 beta、Grok 空完成、取消 499、Gemini 故障转移；DeepSeek/OpenCode reasoning 占位；模型能力与价格、Fable 5.1 版本边界、alpha 搜索仅成功计费；探针未知模型保持能力未知、Claude 原生额度/兑换及重置退避 | apicompat/antigravity、网关及模型/价格测试通过；保留本地账号长上下文计费关闭选项和严格已知重置时间保护 |
| 批量生图优先级 | `d2c2b46c9e28dae24c60771bf8c107e17a8122e1` 按界面和官方规则改为数字小先，同级仍按账号 ID；保留已有值及资格过滤 | 全部 BatchImage 回归通过；不改变文本 OAuth 订阅池优先规则 |
| 管理、审计与运维 | 订阅批量操作、充值 Markdown、账号统计/紧凑筛选、推理倍率、管理及支付页面异步竞态；风控白名单仅调整内容审核，不绕过独立 prompt audit；TypeSafe 同时接入两条审计链；可配置上游请求 ID；Ops P50/P90/P95 全程输出速率 | 请求 ID 剔除 NUL、UTF-8/128 字符边界测试；真实 PostgreSQL 的 Ops 原始/预聚合入口、空值和超时测试通过；未验生产查询成本；用量表 TPS、布局及徽标保持 |
| 插件 HostService | 按目标协议增补可选账号目录、出站身份、Redis KV；账号能力范围取当前运行时绑定及灰度交集，旧句柄撤销；保持暂停/终止/冷却/代理保护；目录剔除凭据和代理密码，主动身份继承本地 UA/指纹 | 宿主权限/撤销/元数据/身份/KV、旧插件兼容与 Cookie Pin 插件全套测试通过；未向现网插件下发新宿主或真实凭据 |

**数据库只追加 253–260**，未改动任何既有 SQL 文件、编号、checksum 或迁移别名：
253 模型白名单及固定目录；254 清理三档限额均为空的旧额度记录；255 充值赠金；
256 审核元数据；257 平台约束；258 上游请求 ID；259 对应非事务并发索引；260 推理倍率。
253 保留旧 `models_list_config` 并双向同步，覆盖初次转换、清空不复活、旧程序写入及再次升级。
旧程序回退后仍只有展示过滤能力，不能强制新白名单；新平台也不能依靠旧程序完整管理。
257 移除配额/组合路由两项固定平台 CHECK，应用、repository、Ent 用同一平台清单校验；
直接 SQL 写入需自行遵守清单，监控 provider CHECK 仍保留并扩展。

**本轮验证记录：**

- 后端 `go test -tags unit ./...` 全量通过；隔离 PostgreSQL/Redis 下
  `go test -tags integration ./...` 全量通过。环境专属、需显式启用的测试可能跳过，
  不将它们算成供应商或生产验证。
- 真实 PostgreSQL 新装全迁移、重复迁移、模型白名单转换/回退写入及额度代际回写验证通过。
- handler/service/repository 的智能路由、预占、WS 重放、插件、额度关键路径定向 `-race` 通过。
- 前端 **318 个测试文件、2570 项测试通过**；lint、typecheck、生产构建通过。
  内嵌 Web/装配测试、Go 宿主构建、Wire 生成及 Cookie Pin 插件测试通过。
- golangci-lint 2.14.0 默认及 `unit` 标签的本次改动增量检查均为 **0 issues**。
  独立提取实施前 HEAD 对照：全量 lint 基线 392 项，最终 391 项（旧问题保留，未将其写成通过）；
  Redis 旧 API 的两处新增弃用提示按 Redis 6.0 兼容要求局部注明原因。最后模型/价格、插件、
  生图优先级、预占与相关 race 回归通过。`git diff --check` 通过。
  日志保存在本机 `/tmp/sub2api-of15-*.log`，不是持久制品；隔离 PostgreSQL/Redis 已停止。

**保留、暂缓与未验证：** r17bm OAuth 订阅池优先，API Key 有限近期评分与健康会话粘性，
同套餐恢复优先/共享预算/实际套餐计费，故障代理隔离，身份/指纹/会话/Cookie Pin，严格冷却、
救治/人工暂停/TOTP，5/2 默认及本地界面全部按确认规则保留；不采用官方临时隔离 fail-open。
固定目录同样不能越过冷却或代理保护。风控白名单不免除独立安全审计。

未执行真实支付、供应商 HTTP/WS、Linux OAuth、生产数据克隆、生产查询成本/负载及故障注入，
本轮也未进行浏览器浅/深色及手机端人工验收。白名单升级会限制原已启用展示名单的调用，
部署前须在获授权后列出生产受影响分组；旧密码重置链接需重新申请。
可选 quota flusher 默认关闭：本轮保护清空重建的不同 quota_id，既有同一行强制重置与并发刷库的
竞态仍需在启用场景单独处理，不作零透支或强一致保证。
品牌、安全联系方式、正式版本序号与发布打包暂缓；本轮已提交，未推送、未执行生产迁移或部署。

### 主分支提交与 TPS 复核（2026-10-13）

用户明确授权提交并合入主分支。提交前本地 `main` 与实施分支均位于
`f61819a8565b569bd3885d98556ca2abfcfed870`；适配提交为
`64bda45c3e53d18810b0f300aff4e7ec48dd1d0c`，通过 `git merge --ff-only` 合入 `main`，
无分支冲突。原有四份研究文档修改一并保留在本轮提交中；此后仅补充提交记录。
未推送、未操作生产，前述完整验收结果及未测边界保持。

本次另行重跑 `UsageTable.spec.ts`，52 项通过。官方目标的用量输出速率与 Ops 统计均用
`output_tokens / duration_ms * 1000`，终点为响应完成，不是收到首字；它取服务端记录耗时，
不能直接等同于客户端点击发送到屏幕显示的全部时间。用户倾向从首个 token 开始算，
本项目用量表仍采用 `output_tokens / (duration_ms - first_token_ms) * 1000`，
首字延迟独立展示，运维保持此前确认的“全程输出速率”；此次未改算法。

补充校验边界：此前 `git diff --check` 只覆盖已跟踪的未暂存改动；完整提交检查另发现
官方原样提示词模板的 11 处及打包 vendor JS 的 1 处行尾空白，保留原始文本/构建输出，
不将完整提交的空白检查写成全部通过。提交前清理了已确认无进程持有的历史空 index.lock。

### 运维 TPS 统一首 token 口径（2026-10-13）

用户明确“一起改，运维页也统一为首 token 起算”，替代此前采用全程耗时的决定。
实施前本地 main 为 `e69ce83b5`；这次修订不变更已经从首 token 起算的用户/管理端用量表。
修订已提交在本地 main：`5d52b46fd951648a9ffffb1ddafbb6ddc1206040`；本次仅补充该结果记录，未推送或部署。

- 运维按每条记录的 `output_tokens / (duration_ms - first_token_ms) * 1000` 计算，再取分位数和平均值。
  缺失或负数首字时间、首字不早于响应结束、无输出和不适用的媒体/安全策略记录不参与统计。
  合法首字时间 0 可参与；没有有效样本显示不可用，不以全程口径补齐缺失时间。
- 中英文标题与提示更新为首字后输出速率；API 字段、系统流量 TPS、计费、数据库结构保持。
  原始和预聚合概览入口共用修改后的明细统计，历史记录查询时使用新口径，不做数据迁移。
- 更正本页及当前实现中较早的分位数笔误：实际始终是 P5/P10/P50 与平均值，未提供 P90/P95。
- 本次验证：隔离 PostgreSQL 的 `TestOpsOutputTPS` 通过，覆盖原始/预聚合入口、
  扣除非零首字等待、首字时间 0、缺失/负数/等于或超过总耗时的排除、空样本及查询超时。
  用量表与运维组件共 56 项测试、修改文件 ESLint、前端类型检查及构建通过；内嵌资源已重建，
  `go test -tags embed ./internal/web` 通过。隔离 PostgreSQL/Redis 已停止。
  未推送或部署；未做生产查询性能或真实供应商验证。

### GitHub 主分支推送（2026-10-13）

用户明确“先推送到云端”，授权推送当前主分支。拉取远端引用后执行普通
`git push origin main`，远端由 `f61819a8565b569bd3885d98556ca2abfcfed870`
快进至 `c87d186e23ba5ff9844afc3ddbfc4bb02097a85c`，包含官方适配提交
`64bda45c3e53d18810b0f300aff4e7ec48dd1d0c`、TPS 修订提交
`5d52b46fd951648a9ffffb1ddafbb6ddc1206040` 及两项结果记录提交。
通过 `git ls-remote origin refs/heads/main` 核实远端完整 SHA 一致。
目标仓库为 `git@github.com:jzg-lab/sub2api-r3-fix.git`；本次仅推送 main，
本条及当前状态文档随后补充提交。未创建标签或 Release，未执行部署或生产迁移，
未核验远端 CI；此前各阶段“未推送”的记录保留其历史含义。

### 生产最小变更部署（2026-10-13）

用户授权将当前主分支部署到服务器，并要求尽量不动现有运行环境。目标为 SSH 别名
`account-manager` 的 `/opt/sub2api-deploy`；固定部署提交为
`609f8b23cd2bb10fe64c1a6fcdf422ece13ff4cb`。由于目标目录存在历史未提交和未跟踪文件，
未直接执行 `git pull`，而是在旁路目录检出固定提交并构建；为保持线上 Chromium 149
运行时兼容，最终基于线上旧镜像只替换新程序和前端资源。

- 只停止并重建 `sub2api` 应用容器；PostgreSQL、Redis、数据卷、Compose、Nginx、业务配置和客户数据未替换或重启。`.env` 仅更新 `SUB2API_IMAGE`。
- 切换前完成 PostgreSQL 自定义格式备份：`/opt/sub2api-backups/releases/key-smart-default-20261013-609f8b23c/postgres-before.dump`（约 2.7 GB，SHA-256 `3ca30825f870d328e99445e92423c9a04607e0ee6146d195e669516d4dfbdfa7`）。
- 运行镜像为 `sub2api:key-smart-default-609f8b23c`，镜像 SHA-256 `d2fbb02d19c21d73aa429690339ceb50638fde9a21d0b2f3a2945c1a652740b1`，程序 SHA-256 `d10adc838555cf183c7aa190120ff729c13e4fafcaab5ca385a5e73d3cbd12e7`。
- 应用启动自动执行缺失迁移 253–260，共 8 个；迁移总数为 330，既有迁移 checksum 保持。迁移 254 清理了定义范围内 330 条三档限额均为空的旧额度记录；执行前已有备份。
- 北京时间约 05:43:21 完成切换，05:43:29 验收后恢复公网入口。应用、PostgreSQL、Redis 均 healthy，公网 `/health` 返回 200，Cookie Pin 健康，管理员接口仍要求鉴权。首次切换因验收脚本未上传而自动回退，未影响数据库；补齐脚本后第二次成功。

验收只覆盖健康、鉴权、只读管理入口、插件、配置、迁移和固定资源摘要；没有发送收费模型请求、修改客户 Key、做压力测试或真实供应商故障切换演练。回退镜像为 `sub2api:key-group-layout-76d211c72`（SHA-256 `2d6624f579aea1e47aecee04053547e1a7f2c7977782474d216e116c3bfc907d`），证据和脚本均保留在上述发布目录；已执行的前向迁移不会随应用镜像回退自动撤销。

### 固定来源与旧版本核实

| 对象 | 本次核验值 |
| --- | --- |
| 用户指定入口 | <https://github.com/Wei-Shaw/sub2api/releases> |
| 目标 release | [v0.2.15](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.15)，非预发布；北京时间 2026-10-09 11:35:49 发布 |
| 官方目标完整提交 | `f2669c8cf62555cd92389b3f55920e9e6e7c6ff2`；通过远端 annotated tag 解引用核实，不采用浮动 main |
| 本项目研究基线 | `f61819a8565b569bd3885d98556ca2abfcfed870`，main；开始时工作区干净，已包含本地 r17bm 适配 |
| 官方 v0.2.8 对照 | `fd80b08c90b55edcad5b00171b53f08721d30da1` |
| 前次官方研究样本 | v0.2.13，`3040209f205472038c1ba745a1bedd2edd9053b1`；研究过不等于合入过 |

“2.8”应对应官方 **v0.2.8**。旧交接材料记载“老板魔改基础上吸收部分 0.2.8 功能”，
也曾使用含 `v028` 的部署名称；这些材料不能证明完整同步，更不能成为本轮实施授权。
当前 Git 是非浅克隆，根提交为
`0c90b37de5710703a98fc3609b8c7138a7bba53d`（r3 源码快照），
本地 HEAD 与官方 v0.2.8、v0.2.15 均无共同祖先。此前部分移植的逐提交映射仍未建立，
不能声称最初分叉于哪个官方版本。

源码交叉证据：官方 `cff3f89850738e3504e35b01c9b4028d62b65a01` 在 v0.2.8 之前
已加入模型调用白名单；本轮实施前本地 `group_models_list.go` 仍为展示配置，未接入官方准入链。
因此本次采用“v0.2.0 起的历史主题回查 + 当前目标全树缺口 + v0.2.13 后新增变化”核对，
必要时追溯更早来源，不仅比较 v0.2.8 之后，也不把所有文件差异都当作缺失功能。

本次 Git 统计：v0.2.8→v0.2.15 为 603 个变化路径；前次研究 v0.2.13→v0.2.15 为
301 个变化路径。后者中 47 个本地文件仍与 v0.2.13 相同、90 个目标路径本地缺失、
164 个属于其他差异，不能据此宣布有 164 个合并冲突。
全树共有 2,494 个路径内容及模式相同、1,243 个同路径不同、537 个仅官方存在、
705 个仅本地存在；统计不推断重命名或行为等价。

### 合并前最终分类

用户要求最后梳理“要改什么、保留什么、可直接合并什么、有什么问题”，再进入下一步合并。
以下为本次审阅清单，不将源码对照写成移植或测试完成。“保留”指行为和数据约束，允许为
兼容新接口修改实现；“直接移植”指已核对的独立补丁，不表示整个文件、提交或版本可盲目覆盖。

| 分类 | 最终处理范围 |
| --- | --- |
| 采用官方功能、结合本地适配 | 模型目录/调用白名单、计费与预占/限额/充值活动、TypeSafe/Cline/Command Code 及平台清单、协议与 WS 修复、管理功能、运维全程输出速率、插件 HostService 配套；按下方完整范围表处理已等价具备与缺失内容 |
| 保留现有行为 | r17bm OAuth 调度及订阅池优先、API Key 有限近期评分/健康会话粘性/拥堵与故障换线、同套餐恢复和客户备用、代理临时隔离、身份/指纹/会话与 Cookie Pin、严格冷却/救治/人工暂停、Linux 授权/TOTP、5/2 默认、本地界面与用量 TPS；依照产品规则，不整文件冻结 |
| 可优先直接移植的已核查补丁 | 易支付通知参数白名单与返回 URL 清除客户端查询参数这两处配套安全补丁；错误透传开关采用服务器返回状态；用量清理弹窗丢弃过时请求结果。相关本地文件与官方 v0.2.13 相同，已阅读至目标版的差异；仍须检查调用契约并执行相应回归 |
| 必须适配，不能原样覆盖 | SQL 历史与新迁移、模型准入与智能路由、预占与重试/换套餐、WS 实际套餐调价、平台校验、调度/身份/插件主链路、依赖与生成文件、承载本地布局的前端文件 |

直接移植候选的源码入口为 `payment/provider/easypay.go`、`payment_resume_service.go`、
`ErrorPassthroughRulesModal.vue`、`UsageCleanupDialog.vue`。易支付安全补丁会拒绝非标准
回调扩展字段，并去掉客户端返回 URL 查询参数，需验证正常回调及查询对账；不重算历史订单。
全程输出速率辅助函数虽然也能无文本冲突加入，但本地用量表口径不同，不能借此接入替换。

目前没有新增产品裁决项。必须完成的技术核查包括：旧迁移 checksum 与回退兼容、实际受影响
白名单分组、重试唯一结算和预占释放、协议转换/WS 的身份及重放边界、平台校验全入口、
插件兼容、管理功能的权限/审计豁免边界，以及运维统计查询成本。实现阶段逐项验证，发现
需要改变已确认规则的新冲突再沟通，不能把本次分类当作已证明全仓兼容。

### 更新范围建议

| 范围 | 官方内容及影响 | 本轮建议 |
| --- | --- | --- |
| 安全与依赖 | v0.2.14 易支付签名重放/伪造回调修复、新装管理员随机邮箱及凭据校验；更早的验证码并发尝试、密码重置一次消费、匿名订单查询限流、上游错误脱敏；Go/网络库及前端安全更新 | 首批适配并独立验证；旧管理员不强制改名或重置密码；不能用整个版本尚未完成作为遗漏安全补丁的理由 |
| 计费与限额 | 删除 Key 后继续其他结算、在途余额预占、Key 创建限制、取消平台限额后重新计数、推理倍率、WS 每轮最新套餐价格与图片输入用量 | 按既有已确认决定及实际命中套餐适配，覆盖异步结算、重试、订阅/余额切换与批量冻结 |
| 模型与协议 | 模型目录与映射、白名单及 glob、Composite 别名；Chat/Responses 工具与角色转换、thinking signature、web_search 历史、SSE 心跳/终态、Grok 空完成故障转移等 | 按链路吸收最终修复，保留身份、会话归属和安全重放边界；不整文件替换网关 |
| 新平台与平台清单 | TypeSafe System One（前轮遗漏）、Cline/ClinePass、Command Code；平台清单驱动后端校验、协议分流、前端账号表单 | 用户已确认一起纳入，分批适配验证；新平台不能只加 UI 或只拷贝平台常量 |
| 支付、账号与管理功能 | 充值赠金/折扣、Claude 原生额度查询/兑换、Codex 远程目录、风控白名单、管理员交互和异步请求竞态修复 | 补齐尚缺功能；遵循官方默认与正常启用条件，保留现有配置；涉及豁免审计的边界在实施前专项核对 |
| 界面与监控 | 官方用量 TPS、运维 TPS 分位数、账号紧凑筛选、无样本健康分修复、表单/轮询/弹窗竞态 | 保留本地布局、主题、徽标和用量表指标口径；吸收业务修复；用户确认新增运维统计采用官方算法并标为“全程输出速率” |
| 插件与基础设施 | 官方 HostService 账号目录、身份/KV 接口及管理功能；构建与发布配套 | 与本地 Cookie Pin 0.3.14、轻量健康、持久证据和救治桥共存；接口权限与签名信任不放宽 |

各范围仍须按固定源码列出“已等价具备 / 采用 / 适配 / 保留 / 暂缓”的明细，不能将上表
理解为每个官方特性已经完成语义审查。旧研究中的“全部完成”或历史测试不能替代本轮验证。

### 已确认的保留项与实际冲突

保留项沿用[现行产品规则](upstream-integration-policy.md)，不重新征求已经明确的选择：
OAuth 按 r17bm 调度；API Key 有限近期评分和健康会话粘性；同套餐先恢复、再客户备用；
共享预算、真实输出后不重放、响应归属与实际套餐计费；原身份/指纹/会话改写与 Cookie Pin；
老板严格冷却；无代理直连、显式无效代理拒绝；质量范围、人工暂停/终止和联合毕业证据；
Linux 授权/TOTP；并发/优先级默认 5/2；本地主题、渠道卡片、探针独立页和密钥厂商筛选。

已确认待实施的官方选择也不重问：调用白名单沿官方语义转换、赠金不参与返利、
未删除 Key 上限 200/固定小时创建 60（各配置 0 不限制）、默认启用在途预占且无法估价默认放行、
平台三档限额全部取消后重设从零计数。历史账单和已有余额不重算。

| 冲突或衔接点 | 本次源码事实 | 拟处理方式与验收 |
| --- | --- | --- |
| Git 来源不同 | 无共同祖先，且存在大量本地独有能力 | 按官方功能提交及最终实现选择性移植；不使用 `--allow-unrelated-histories` 强并，不制造完整官方祖先关系；每批保存来源映射 |
| SQL 编号与旧结构 | 官方 232–242 中有 15 份本地缺失 SQL；本地已到 252，含救治、TOTP、智能路由，且早期有同号不同名历史 | 保持所有旧文件/checksum/别名；根据实际结构与依赖追加本地迁移，预留 253 起、实施时重新查占用；数量不等于必须新增 15 份；并发索引保留 `_notx` |
| 白名单 × 智能路由 | 官方中间件在主组鉴权后、Composite 改写前检查单组；本地候选组在后续路由中逐个选择 | 每个候选以客户端公开模型名独立准入，不让主组拒绝提前挡住合格备用，不让换组绕过白名单；HTTP/WS 每轮、模型列表、鉴权缓存、别名和多解析器防绕过一起适配 |
| 白名单迁移与回退 | 官方 235/236 会把旧展示列改名/收敛；本地 250 专门修复过旧展示列 | 接受既定权限变化，但不能照搬删改旧列；确定兼容转换及旧程序回退方案，验证已清空配置不被旧值复活；部署前另列实际受影响分组，本轮未查生产 |
| 预占 × 换套餐 | 官方预占挂在请求 context，并由异步计费接管至余额缓存扣减；本地会重入 handler、更换实际套餐 | 同次尝试不能重复占款；换套餐后按实际余额/订阅、价格更新预占，释放/续期/取消/任务丢弃均验证；不能阻断合格订阅备用或在结算前提前释放；批量图片不叠加已有冻结 |
| WS 调价 × 备用套餐 | 官方后续轮通过原 Key 鉴权快照重取相同主组价格；本地 WS 首轮可能已命中备用套餐 | 刷新已绑定的实际客户套餐价格，不能退回主组计费；不把调价变成换账号/搬会话；覆盖管理员调价、备用/主组差异及查询失败 |
| OAuth 与转发修复 | 官方也修改网关重试、流终态与 WS 历史；本地刚加入分型恢复、插件公共故障隔离 | 单独吸收协议修复；保持 r17bm 内层恢复、身份改写和失败归因；不能把公共插件故障计为账号失败或借签名恢复放宽重放 |
| TPS 数值及布局 | 官方用量/运维为输出量除以总耗时；本地用量表扣除首字等待，并排除不适用类型 | 用量表保留紫/青双徽标、当前计算口径及无公式提示，不重复添加官方 TPS；运维新增分位数采用官方算法，明确标为“全程输出速率”；其他零倍率/长上下文文案修复可独立采用 |
| 平台校验位置 | 官方 242 删除配额平台与组合路由的两个 CHECK，改由应用、repository、Ent 同源校验；监控 provider CHECK 保留 | 若纳入新平台，校验入口、导入、表单、路由、配额与历史数据成套适配；保留本地所有合法平台；直接写库绕过应用校验的影响和旧程序兼容必须明确 |
| 依赖与生成文件 | 官方 Go 1.27.2；本地 Go 1.27.0。官方 package.json 未保留本地 pnpm 固定版本，并使用较旧 npm xlsx | 保留 pnpm@11.21.0、workspace 安全覆盖/构建脚本许可及 SheetJS 0.20.3；补入适用安全升级后生成锁文件；Ent/Wire 由本地最终 schema/providers 重建，保留本地字段和启动/停止接线 |

易支付已做当前源码对照：本地 `VerifyNotification` 缺官方回调参数白名单，
`CanonicalizeReturnURL` 仍保留用户查询参数；官方修复提交为
`d1aac6b98989b79d66c0f52bd18dc8c3142e7601`。建议作为第一批必须处理的安全修复。
未知当前是否启用该支付渠道；本轮没有调用真实支付接口、利用验证或调查历史订单。
非标准支付通知扩展字段可能被新规则拒绝，需用现有查询对账路径验证兼容，不能为兼容放宽验签。

### 拟实施顺序及完成条件

用户已确认按以下步骤本地实施；不同批次用于审阅与验证，不预设多次部署。

1. **固定与补齐清单**：复核本地最新 HEAD、工作区及目标 SHA；复用或创建隔离集成分支。
   根据全树与官方历史主题去重，逐项记录来源、现有等价实现、差异、取舍、受影响调用方和回归。
   补查旧研究未覆盖的 OAuth/订阅 UI/清理任务/异步队列等，新的产品冲突先讨论。
2. **安全及可独立修复**：易支付、新装管理员、验证码/重置链接、错误脱敏、前端竞态与适用依赖。
   复用官方失败回归证明修复，同时验证正常支付、已有管理员启动与本地构建保护。
   密码重置存储切换可能使升级前链接失效，发布说明明确要求重新申请。
3. **模型准入与计费闭环**：白名单、模型目录/价格、Key 限制、平台限额、删 Key 结算、充值优惠、
   在途预占及 WS 逐轮计费。接口、缓存投影、repository、异步任务、schema 和迁移成套适配。
4. **平台及协议**：按最终范围补齐 TypeSafe/Cline/Command Code 和平台清单，再整合受其影响的
   HTTP 三入口、多协议分流、WS、Composite、监控/配额与模型发现；独立协议修复可提前到第 2 批。
   官方仅 Claude Code 分组的降级组路径也要区分内部账号来源与客户计费套餐。
5. **插件与界面**：整合官方 HostService 与现有宿主/插件保护；管理表单复用本地共享组件和布局，
   补齐新功能入口/国际化/导入导出，保留本地定制；按指标决策处理运维新增统计。
6. **统一验收及记录**：各批先跑相关现有回归，最终跑受影响后端完整包及重点 race、前端测试/
   typecheck/lint/构建、插件全包/桥接与代理隔离；重建主前端内嵌资源和必要生成代码。
   更新当前实现、规则及本页采用/保留/暂缓清单；只在真实提交后记录结果 SHA。

关键验收场景：

- 三种文本协议 × 普通/流式 × 同套餐/备用 × 余额/订阅，覆盖权限/白名单、单次 RPM、
  重试总预算、预占释放和唯一结算；WS 安全首轮、后续调价、图片输入和响应归属单列。
- OAuth 与 API Key 的分型评分、等待、首输出/断线行为；同账号身份稳定、独立对话隔离、
  换账号使用目标原身份；人工暂停/终止、严格冷却、质量范围、插件 unknown/公共故障均不绕过。
- 数据库隔离环境验证新装、现有结构升级、重复执行、非事务索引及旧 checksum 不变；
  功能转换后新增数据的回退兼容单列。生产数据克隆及正式部署须在相应授权后安排。
- 运维分位数即使使用预聚合概览也额外查询使用明细，应验证代表性数据量下的查询成本、
  超时、无样本及调用取消；测试通过不等于生产性能已验收。
- 本地主题、用量徽标、智能路由表单、渠道卡片、探针入口、新平台表单及关键管理页面，
  验证浅/深色、手机端与竞态，源码和内嵌资源一致。

### 待对齐事项与本轮验证边界

| 编号 | 事项 | 状态 |
| --- | --- | --- |
| OF15-01 | 固定官方 v0.2.15 作为本轮方案目标 | 用户已确认；不追随 main 或后来新增 release |
| OF15-02 | TypeSafe、Cline、Command Code 及配套平台清单纳入范围 | 用户已确认“一起纳入，分批适配验证”；执行安排仍见 OF15-04 |
| OF15-03 | 用量表与运维新增统计的口径 | 用户已确认采用官方运维统计，明确标为“全程输出速率”；现有用量表 TPS 和徽标保持 |
| OF15-04 | 根据最终范围安排本地实施 | 用户已明确授权按最终清单开始本地整合及验证；已在工作区适配，不包含提交推送、发布或部署 |
| OF15-05 | 作者原有订阅池优先 | 用户已确认保留原行为、开关及现有配置；不改成数字优先级先、仅同级 OAuth 优先 |
| OF15-06 | 无可用账号时是否绕过代理临时隔离 | 用户核对指定 r17bm 源码后已确认保留当前行为；不采用官方绕过隔离的第二轮选择，API Key 灵活选路也不豁免该保护 |

截至本次答复，已发现并提交用户裁决的产品取舍均已对齐；其余迁移、计费、路由及插件衔接
属于按既定规则完成的适配和验证工作，不视为用户尚未回答的问题。当前结果与未测边界见本节开头；
后续若发现新的行为冲突再单列沟通。OF15-04 已获独立明确的本地实施授权，不扩展至部署。

安全报告地址、本项目正式版本序号仍按原规则待提供/确定；不阻塞本轮研究，不编造官方
同步完成的版本前缀或把官方邮箱写作本项目联系人，正式发布前处理。

研究阶段已核验 release API/标签完整提交、非浅克隆及祖先关系、上述路径统计、迁移清单、
易支付/新装管理员、模型准入、预占生命周期、WS 调价、平台清单、TPS 及依赖差异源码。
只 fetch 官方对象供读取，未 checkout/merge/cherry-pick 官方源码；没有制造无共同祖先的
merge-tree“冲突数”。当时未运行业务/集成/构建测试，也未改配置/SQL/应用代码。
随后本地实施及验证结果已更新在本节开头；历史 r17bm 测试不作为官方合并验收。

### 追加调度核查与潜在冲突（2026-10-12）

用户继续要求检查潜在冲突，并询问“同一优先级是否 OAuth 先于 API Key”。
前述“不连接生产”是首轮研究的操作边界；本次为回答实际状态，追加只读 settings/容器核验，
没有改任何线上配置或执行请求实验。镜像与设置证据见[部署状态](deployment-state.md)。

**调度结论修正：**先前“混合池不强制类型排序”表述不完整。本地和官方均保留作者原有
`SubscriptionPriority`：高级调度与订阅优先同时开启时，先在 ChatGPT 订阅账号池选取，
无法取得槽位再尝试普通池。它依据 OAuth 的 `plan_type` 分类，不覆盖全部 OAuth；
也不局限于相同数字优先级。源码测试中 Priority 10 的 Plus 可以先于 Priority 0 的 API Key。
已有适用会话/响应硬绑定先行；Priority 在高级评分中也不是无条件严格层级。
线上高级调度、粘性加权、订阅优先均为 true，仍运行已记录的 `76d211c72` 镜像。
当前主分支同样保留订阅开关，但已加入 r17bm 分型修订，不能将主分支全部行为当成线上现状。
已向用户澄清“保留原作者订阅池优先”与“改成数字优先级先、仅同级 OAuth 优先”的区别，
用户明确选择保留作者现有订阅池优先，已同步产品规则；本轮不改实现或配置。
已有测试只阅读，未重跑。

| 追加核查项 | 固定源码差异与风险 | 计划处理 |
| --- | --- | --- |
| 原有订阅优先开关 | 三个样本（线上提交、本地主分支、官方目标）都保留订阅池分支；官方默认 false，线上明确 true | 用户已确认保留作者现有订阅池优先；不以官方默认值覆盖生产设置，不新增全部 OAuth 优先批次 |
| 普通 Top-K 扩展 | 官方 `trySelectByLoadBalancePool` 只有成本相关扩展；本地 r17bm 还在普通首选池无槽位时尝试池内其他合格账号 | 保留 r17bm 扩展和共享获取/复核预算；覆盖首选全满而池外仍空闲，不能退化成排队或过早换客户套餐 |
| 分型评分、粘性和超时 | 采用官方整文件会删除 API Key 近期统计输入、加权模式下 API Key 健康硬绑定、OAuth 独立首输出配置及 API Key 有界断线补收 | 按已确认分型行为保留，官方修复逐段适配；验证订阅池开/关与两类账号组合 |
| 管理员账号池回退 | 官方调度包装与本地 `nextOpenAIAccountPoolFallbackGroupID`、临时可用等待、跨组共享失败账号路径不同 | 保留内部账号来源与客户套餐的区分；不能丢失共享排除、误切收费套餐或跳过 OAuth 内层恢复 |
| 代理临时熔断 | 官方在无可用账号且存在活动熔断时，第二轮选择绕过代理临时隔离；指定 r17bm 与本地坚持隔离，并另有 CONNECT 故障的短隔离/迟到成功保护 | 用户已确认保留当前行为；不采用官方隔离绕过，也不放宽显式无效代理、账号限流或人工暂停。官方判断只检查存在活动熔断，不能说已证明本次无账号的唯一原因是它 |
| 请求身份头 | 官方 `buildUpstreamRequest` 用通用头白名单；本地按 machine 模式处理 Codex 身份头，并有独立会话/身份构造 | 保留用户明确要求的身份与模式边界，移植 web_search、协议与终态修复时不顺带替换头处理 |

代理隔离取舍的解释依据：隔离以进程内 proxy ID 为单位，同一配置代理下多个账号受影响。
源码默认在一分钟内累计两次流故障事件后隔离十分钟，三秒内集中断线合并计数；本地显式
CONNECT 链路故障另走最长五秒短隔离。到期自动解除；普通流成功可清除流故障记录，旧流迟到
成功不能提前清除 CONNECT 隔离。以上为源码默认，未核验线上实际阈值，也未做故障注入。
官方第二轮仅绕过该临时隔离，不解除账号限流、人工暂停或无效代理检查；重新选账号不等于
保证发起一次且仅一次模型请求。它可能发生在外层客户备用套餐处理之前，不能宣称所有备用
线路已经穷尽。故障代理提前恢复时可增加成功机会；仍坏时可能重复等待/失败。
本地保持隔离并按已有规则寻求其他合格线路；若没有可用线路，请求仍可能失败。
用户在以下指定来源核验后明确“就保留我们当前的”，本项已定案并同步产品规则。

本次用户另指定
`https://github.com/jzg-lab/sub2api-r3-duokai/tree/delivery/r17bm-9020591-source-20261010`，
远端分支重新核验为 `e2c3fd5089115277174571b30a47fa81ab3ee838`，本项目仍为
`f61819a8565b569bd3885d98556ca2abfcfed870`。该来源树哈希为
`86c8ec51e2f626b920aa4018b54dd141b624cda1`，与此前采用的 r17bm release 提交
`1f7d36c60f361c93c828cec2a1516f11e852608f` 完全相同，不是另一套更新的实现。
来源 `openai_proxy_stream_circuit.go` 与当前本地逐字相同；来源调度包装明确不因候选耗尽
重新放行隔离代理，并包含账号池回退、有限临时可用性等待和普通 Top-K 外候选扩展。
它保留订阅池优先开关，两类账号都使用作者运行时评分；本地另仅对 API Key 接入近期统计、
保留健康会话硬绑定及拥堵时灵活选择。上述来源是老板 r17bm，与 Wei-Shaw 官方 v0.2.15
分别记录，不把“跟随作者”误写成整文件覆盖或取消既有 API Key 调整。
本次只读对照源码与已有测试，未重跑调度/故障回归，未改变应用代码、运行配置或部署。

追加源码依据：`openai_account_scheduler.go`、`account_recent_stats.go`、
`gateway_scheduling.go`、`openai_proxy_stream_circuit.go`、`openai_gateway_forward.go`；
回归入口含 `openai_account_scheduler_test.go` 的 `SubscriptionPriority*`、
`openai_account_scheduler_capacity_test.go`、`account_recent_scheduler_test.go`、
`openai_proxy_chain_circuit_test.go` 及既有身份/智能路由/计费测试。
这些是已证实的实现差异和组合风险，尚不是合并候选的实测失败清单；未做全仓无遗漏保证。

## r17bm 来源保全与调度对照（2026-10-12，已合入主分支并推送，未部署）

### 当前实施授权

用户在审阅上述方案后明确要求新建任务，交代背景并按文档修改。授权本轮调度修订与下文
“r17bj 至 r17bm 的其余更新与合并范围建议”的本地源码适配、必要测试和文档维护；
固定目标为 `1f7d36c60f361c93c828cec2a1516f11e852608f`，本项目实施前提交为
`54a0a7e0233a856e7a84a454eec78668bc0c0cef`，保留两份规则/版本文档既有未提交改动。
初始授权仅限本地适配。用户于 2026-10-12 追加明确授权提交、合并主分支并上传代码；
不包含发布制品或部署。适配分支为 `codex/r17bm-routing-adaptation`，已快进合入主分支并推送；结果见下节。
实施结果及本次验证见下节；下方“未授权”等表述保留其研究阶段历史含义，以本段为当前授权。

- 用户指定原仓库 `delivery/r17bm-9020591-release-20261010`，并明确授权先保存至
  `https://github.com/jzg-lab/sub2api-r3-duokai`，再检查调度影响。
- 原仓库 Git 返回 Repository not found，分支 API 返回 404，无法核定交付分支头。
  通过用户 fork 的提交 API 取得分支名中标出的源码提交
  `9020591cbac92fa8e0cb5612a78d89fdcc74c2ac`（北京时间 2026-10-10 20:24:53），
  再从该 fork fetch 完整提交历史并推送至 `codex/r17bm-source-9020591`；
  `git ls-remote` 已核验目标分支为上述完整提交。未覆盖 fork 的 main。
  这是已保存的源码提交，不冒充已核验的原交付分支最终打包提交，也未保存发布附件。
- 本项目检查基线 `54a0a7e0233a856e7a84a454eec78668bc0c0cef`；开始时规则文档及本页
  已有未提交改动，均保留。未将源码合入本项目，未修改应用代码、线上设置或部署。
- 相对前次对照 r17bl `8811fdfb49027a3e15262b5fa0438cb6a2be46cc`，源码树涉及
  26 个文件。OpenAI 高级调度增加普通 Top-K 候选获取并发槽失败后的候选扩展，保留原
  首选路径，并在共享获取/复核预算内寻找其他合格账号，避免有剩余容量却在首选池排队。
  64 次限制属于选账号时的槽位获取/数据库复核，不是向模型发起 64 次业务重试。
- 插件新增轻量存活检查；检查超时时拒绝新请求，对仍在途的流保留最多两分钟恢复/排空
  宽限。共享插件不可用不再触发账号轮转、健康扣分或伪装成供应商故障，日志单独归因。
- 插件移除对基础 Transport 的显式 HTTP/2 初始化，使克隆后的不同代理路由各自初始化
  连接池，修复跨代理/直连可能共享 HTTP/2 池的问题。已有新增代理隔离回归源码。
  该修复涉及实际出口隔离，不能由此推定此前用户的 overload/429 根因。
- 本次检查范围内，核心 Codex 身份文件、ChatGPT 请求头文件、OpenAI 旧调度文件相对
  r17bl 无差异。用户最新方向是尽量沿用作者账号调度，重点适配外层套餐路由，API Key
  可更灵活；需要保留原调度完成/安全重试边界，并让本地近期统计与外层路由同样识别
  插件公共故障，不能把它当成多个坏账号或坏套餐。具体移植范围尚未授权实施。
- 已完成 Git 来源保全核验、差异及关联回归源码阅读；未运行本次业务测试、插件真实
  验收、生产日志调查或部署。原交付分支最终头及发布制品仍未核验。

### r17bm 交付分支核验与本地衔接研究

上述为源码保全阶段记录。用户随后提供 fork 的 branches 页面并要求继续检查，现补充核验：

- 来源 `https://github.com/jzg-lab/sub2api-r3-duokai`；交付分支
  `delivery/r17bm-9020591-release-20261010` 固定为
  `1f7d36c60f361c93c828cec2a1516f11e852608f`，提交时间北京时间 2026-10-10 21:45:33。
  源码分支 `delivery/r17bm-9020591-source-20261010` 为
  `e2c3fd5089115277174571b30a47fa81ab3ee838`；两次远端核验一致。
  两者与此前保存的 `9020591cbac92fa8e0cb5612a78d89fdcc74c2ac` 文件树完全一致，
  树哈希 `86c8ec51e2f626b920aa4018b54dd141b624cda1`。仅 fetch 对象，未切换或合并本项目分支。
- r17bl 至本次交付仍为 26 文件变化；相对本项目已整合的来源 r17bj 为 78 文件，
  包含中间授权刷新、WS 历史和救治/流终态等增量。不能把新增连接修复当作全版本同步。
- 新增普通 Top-K 外候选扩展发生在首选池无法取得并发槽后，沿用原评分、候选资格和共享
  64 次槽位获取/数据库复核上限；不是给每个模型请求增加 64 次上游调用。粘性成功路径、
  原评分公式与核心身份文件未在本次增量中改写；并非所有 OAuth 拥堵都会直接走扩展路径。
- 插件存活检查从含业务状态锁/持久日志的检查分离。只有存活超时且进程仍活着、有在途请求
  时保留最多两分钟宽限，同时拒绝新请求；恢复可继续用原进程。显式不健康、进程退出等
  不等价于超时宽限。共享插件故障用明确类型和日志归因，不循环账号、不扣原调度健康分，
  但仍是实际服务失败，不从服务失败统计中隐藏。
- 以作者新代理隔离测试通过 Go overlay 检查本地插件源码，未改检出文件：6 个场景中
  4 个 HTTP/2 场景失败，复现请求 B/直连实际沿用 A，或先直连后代理请求仍走直连；
  2 个 HTTP/1 场景通过。这是本地隔离网络复现，不是生产流量或 429 根因证据。
- 从固定交付提交提取临时插件源码，同一代理测试的 6 个场景全部通过；另通过轻量健康、
  原状态保留、取消检查及元数据用例，共 5 个顶层测试、含子测试 11 项，零跳过。
  使用 Go 1.27、`GOMAXPROCS=2` / `-p 2`，只使用本地模拟上游/代理。
  日志位于 `/tmp/sub2api-r17bm-review.4EZiSJ/local-proxy-test.log` 与
  `upstream-plugin-test.jsonl`；临时目录不作为交付制品。
- 本地衔接建议：OAuth 先完成作者内层适用的选择、等待和安全重试，外层仅在套餐不可用/
  内层恢复机会结束且全局预算仍有余量时接管。当前 `nextSmartRoute` 在原账号重试之前
  返回、跳过临时可用性等待及近期统计覆盖原 OAuth 分数的本地改动需要按最新规则适配。
  作者 Top-K 扩展优先直接复用，不再重复实现容量池搜索；API Key 才保留必要的质量调度调整。
- 套餐失败偏好、近期账号统计和日志必须识别公共插件故障；特别是流内错误快照不能绕过
  排除逻辑而误扣账号成功率。插件故障不能靠另一个同依赖 OAuth 账号修复；独立 API Key
  的安全兜底需单独验证依赖与派发状态，不能把任意插件错误统一转成跨组重放。
  外层仍需补齐 `prompt_cache_key` 会话识别，保留实际套餐计费及总预算。
- 未运行宿主调度/插件进程集成回归、生产探测或发布附件验签；此阶段只验证上述插件定向
  用例。未改变程序、插件安装、数据库或线上配置，未提交推送、合并或部署。
- 后续方案对齐中，用户于 2026-10-11 明确取消“OAuth 耗尽后才使用 API Key”的强制顺序：
  混合套餐沿用作者账号选择，仅对 API Key 接入本地质量评分，外层保留本地智能路由。
  已同步修订产品规则；仅记录选择，未实施程序变更，不改变上方定向验证的范围与结论。

### r17bj 至 r17bm 的其余更新与合并范围建议

用户要求检查作者其他更新是否可在本次一起合并。2026-10-11 再次读取 fork 分支，最新仍为
上述固定 r17bm 交付提交；不是发现了比 r17bm 更晚的版本。本地比较基线仍为
`54a0a7e0233a856e7a84a454eec78668bc0c0cef`，产品规则和本页既有工作区改动保留。
本节是具体范围建议，尚未获得这一整套源码实施、提交推送或部署授权。

| 范围 | 实际变化 | 建议与适配边界 |
| --- | --- | --- |
| 存量账号刷新 | 管理员单个/批量、OpenAI 专用刷新和 CRS 进入共用刷新锁，保护上游令牌轮换至落库；新鲜 CRS 凭据不重复刷新 | 一起采用；保留直连、显式代理校验、TOTP 及本地 Wire 接线 |
| 授权失效及迟到结果 | 统一区分 access token 到期和撤销/refresh token 失效；过时刷新失败不能污染新授权或管理员状态 | 一起采用；撤销状态需要重新授权，不能解释为所有 401 都停用或不可恢复 |
| 新探针模板准入 | 新凭据/模型/路由模板在一次完整 2xx 转发前不自动探测；迟到结果不能放行新模板 | 一起采用；完整传输准入与语义成功/救治毕业仍是不同条件 |
| 探针持久保护 | 退避、Retry-After、操作状态跨插件重启保存；探针每次操作只外呼一次，模糊结果保存为 unknown，后续宿主/插件探针均受保护 | 用户已于 2026-10-11 确认纳入，接受人工处置：按账号及精确 operation ID 对账后，在其他保护条件满足时才允许后续探测；不重放原操作、不伪造成功、不清空冷却，可能延迟救治恢复；尚未实施 |
| 业务与探测证据分离 | 单独记录探测通过、业务派发和业务完整成功，插件面板新增持久证据展示及窄屏适配 | 一起采用；不把探针成功当业务质量保证，不改变客户计费或主前端布局 |
| SSE 终态与诊断 | 兼容 event 字段、多行数据；待定裸错误可由后续权威完成澄清，明确失败不覆盖；保留有限失败元数据和网络阶段分类 | 一起采用；与本地首输出、取消、用量、近期统计和智能路由组合验证，不用 HTTP 200 冒充成功 |
| WS 历史补全 | 补齐有序消息、工具调用和可用加密推理信息，去重时保留后续补全数据 | 一起采用；不放宽已有响应归属、已输出内容或已建立会话的重放限制 |
| admission 拒绝告警 | 识别上游明确的会话/状态准入拒绝，按账号/类别跨重载去重告警 | 一起采用观测；该机制不修复/绕过上游拒绝，也不新增账号或模型切换 |
| 打包与插件版本 | 参考插件到 0.3.14，核对 manifest 与实际编译身份一致；宿主配套支持持久目录和轻量健康检查 | 主程序和适配后的插件一起验证；保留本地签名信任与 Linux 授权工具，不覆盖已有正式制品 |
| 独立桌面重授权工具 | 扩展撤销/会话终止错误识别 | 继续排除该已删除工具及其发布清单；保留本地 Linux 授权/TOTP 功能 |

上述建议连同前节调度容量扩展、插件故障隔离、HTTP/2 出口隔离及已确认的本地路由修订，
可在同一轮源码整合中按行为适配；不建议拆掉互相依赖的宿主/插件保护链路，也不整文件覆盖。
官方版本更新继续单独处理。无代理直连、质量范围、手动暂停/终止、救治毕业证据、并发/优先级
默认 5/2、实际套餐计费与前端定制均保留；本轮取消强制 OAuth 类型顺序的最新规则优先。

- 原来源 r17bj 至 r17bm 共 78 文件，35 个测试/测试工具文件，新增 6,629 行中 4,279 行
  属于测试/测试工具路径。没有 PostgreSQL 迁移、Go 依赖清单或主前端目录变更；插件自带 UI 有改动。
- 新持久状态落在插件根目录 `state/<pluginKey 的 SHA-256>`，属于新增本地文件，不是无状态更新。
  账号日志按两个约 8 MiB 段轮转，不预分配；账号数增加时总占用仍会增长。业务派发/完成等
  记录有同步落盘，需验证目标机器磁盘延迟和高并发开销。状态目录异常会影响插件启动或探针准入；
  回退旧插件会失去新增持久保护，不能删除 unknown 记录冒充问题已解决。
- 对本地 HEAD 与固定交付提交执行 `git merge-tree --write-tree --messages`，只生成临时
  Git 对象，未修改检出文件或索引；报告 13 个文本/修改删除冲突。集中于发布配置、OAuth
  服务字段、调度与凭据测试、流式透传、插件运行时/传输、插件版本说明及已删除桌面工具。
  自动合并无冲突的调度文件仍包含本地质量覆盖和外层接管差异，不以文本通过代替行为验收。
  原始预演 `/tmp/sub2api-r17bm-merge-preview.txt`。
- 在固定参考插件临时源码上，新增执行持久退避、崩溃恢复、并发日志/轮转、unknown 人工对账
  约束、模板准入、宿主/插件探测隔离、SSE 终态、拒绝告警等定向测试：31 个顶层测试，含子测试
  76 项全部通过、零跳过。日志 `/tmp/sub2api-r17bm-review.4EZiSJ/evidence-admission-test.jsonl`。
  此结果不代表本地合并后通过；未运行本轮宿主授权/计费/调度组合回归、真实供应商或生产压测。
- 用户随后明确答复“纳入，接受作者的人工确认机制”，已将此项产品决定同步至
  [探针持久保护规则](upstream-integration-policy.md#探针持久保护)。本次只记录范围与取舍，
  未开始源码合并，不将此答复扩展为提交推送或部署授权。

### r17bm 本地适配结果

- 本项目实施前：`54a0a7e0233a856e7a84a454eec78668bc0c0cef`。来源仓库
  `https://github.com/jzg-lab/sub2api-r3-duokai`，指定分支
  `delivery/r17bm-9020591-release-20261010`，完整提交
  `1f7d36c60f361c93c828cec2a1516f11e852608f`，源码树
  `86c8ec51e2f626b920aa4018b54dd141b624cda1`。
- 从已核验的 merge-tree 预演按文件移植来源增量，逐项适配行为冲突；未执行整分支 merge。
  本地工作分支 `codex/r17bm-routing-adaptation`；保留启动时两份规则/版本文档的既有修改。
  初次本地验收时尚未提交、暂存、推送或合并 main；2026-10-12 的追加合并结果见下。
  **未签发制品或部署。**
- 采用上述 r17bj→r17bm 范围中的共用刷新租约/CAS、完整 2xx 模板准入、持久退避与 unknown
  精确人工对账、业务/探测证据分离、SSE 分类与诊断、WS 历史补全、Top-K 容量扩展、
  插件健康隔离和 HTTP/2 代理池隔离。插件源码身份 0.3.14，不表示已发布该制品。
- 调度按最新规则分型：OAuth 保持参考评分、逃逸、等待、同账号恢复和默认超时行为；
  API Key 健康绑定及有限质量加权保留，删除可靠度硬筛；混合池无新增类型批次。
  三种文本入口内外层共享预算与失败账号，先套餐内恢复再客户备用；WS 只守安全首轮。
  显式 `prompt_cache_key` 复用原 session 提取，跨请求保留健康备用套餐。
- API Key 原首输出配置保持 180/600 秒，OAuth 独立配置默认 0；OAuth 协议转换/透传不附加
  本地 180 秒断线补收。HTTP 插件派发前明确不可用可尝试实际不依赖插件的候选；模糊派发及
  WS 不新增该兜底。共享插件故障不污染账号成功率。
- 保留本地 Linux 授权/TOTP、无代理直连与无效代理拒绝、质量范围、人工暂停/终止、
  毕业证据、默认并发/优先级 5/2、套餐计费、前端定制、身份/指纹/会话改写与签名信任。
  Wire 从本地 provider 重建；发布配置仅更新配套插件引用，保留本地 auth-browser 打包。
  排除两个已删除的独立桌面重授权文件；官方新版、主前端及数据库迁移/校验和/依赖未改。

本次验证与限制（本地工作树）：

- 后端 `go test -tags unit` 完整包测试通过：`internal/service`、`internal/handler`、
  `internal/handler/admin`、`internal/repository`、`internal/config`、
  `internal/server/middleware`、`internal/server/routes`、`pkg/pluginapi/v1`；
  `internal/web` 内嵌资源检查通过。此为涉及包的验证，不是整个后端所有包全测。
- 定向 `-race` 回归通过：OAuth 刷新租约/CAS、分型评分/粘性/等待、HTTP 三入口普通/流式恢复、
  共享重试预算与套餐失败偏好、会话提取/套餐亲和、按实际插件绑定筛选独立路径、
  插件公共故障统计排除、WS 首轮同账号 429 恢复与重放边界、首输出分型及身份保留。
  插件模块 `go test ./...` 全包通过；持久证据与 transport 定向 race、HTTP/2 代理隔离回归通过。
- 插件 UI Bridge 的 `node --test tools/ui/bridge.test.mjs` 共 11 项通过；本地模拟界面验证
  960px 浅色和 375px 深色，整页无横向溢出，证据表可横向滚动，unknown 对账与存储异常可见。
  未对真实插件配置或探针执行操作。最终 `go build -tags embed ./cmd/server` 及
  `git diff --check` 通过；未重建未改动的主前端。
- 回归期间先复现并修复代理隔离、会话提取/插件失败统计、总预算终止时漏记套餐失败偏好，
  以及低优先级 API Key 样本影响无样本优先级组次序的问题。完整 service 测试曾因旧超时夹具
  未显式标记 API Key、SSE 分类预期及 CAS 替身漏实现冷却字段失败；修正夹具后完整包通过。
  既有通用调度测试对 `unit` 替身的引用已移到相同标签文件，保留原断言。
- 完整 service 包通过后，最终优先级组修复及测试文件调整又通过默认和 `-tags unit` 两种模式的
  `-race -run 'TestRecentQuality|TestRecentAccount|TestConversation'` 定向验证；未将此前完整包结果
  冒充修复后的再次全测。旧研究目录和历史通过记录不作为本次结论。
- 未访问生产、未做真实供应商收费探测、独立真实数据库集成或性能压测；未验证真实客户端
  五次重连节奏和目标 Linux 自动授权。同步日志磁盘成本、OAuth 恢复参考等待后连接占用、
  跨账号缓存损失及可能重复上游费用仍须在实际环境评估。unknown 人工对账可能延后救治恢复。


### r17bm 主分支合并与上传（2026-10-12）

- 用户明确追加要求“合并到主分支，上传代码”；仅执行提交、主分支合并及 GitHub 推送。
- 合并前本地 `main` 与新 fetch 的 `origin/main` 均为
  `54a0a7e0233a856e7a84a454eec78668bc0c0cef`；无远端新增提交或合并冲突。
- 适配结果提交为 `a31453340f8fe7ee0b11a0f3e647f98945f57532`，从
  `codex/r17bm-routing-adaptation` 以 `--ff-only` 快进合入 `main`；
  已成功推送至 `git@github.com:jzg-lab/sub2api-r3-fix.git` 的 `main`。
  本条记录及当前状态修订由后续纯文档提交保存，不改适配源码。
- 本次没有新增程序修改，沿用上节已完成的源码测试；提交前差异检查通过。
  不将此次上传表述为新一轮全量测试、正式发布或部署；未创建标签、签发插件或操作生产。

## 前次研究：老板 r17bk（待确认，未合并）

2026-10-08，用户再次提供老板仓库的 branches 页面，要求先查看更新并讨论合并问题。
本节仅记录本次源码对照及合并预演，不构成 r17bk 实施、迁移、发布或部署授权。
下方 r17bj 与前端适配的历史记录保持原有含义。

### 固定研究样本

| 对象 | 本次核对值 |
| --- | --- |
| 来源仓库 | `https://github.com/weix112233/sub2api-r3-duokai` |
| 新交付候选 | `delivery/r17bk-reauth-recovery-20261007`；`56031be8315ce0899f13e9e720ab7c201e6ed50c`，提交时间北京时间 2026-10-08 00:43:20 |
| 上次已合入来源 | r17bj；`a84149c1fcb22b9ce120c84240164185a455fbd3` |
| 本项目研究基线 | `b8327df8cbcb3e88280369e20b282cae97a0748b`；开始研究时 main 工作区干净 |
| Git 共同基线 | `dc1c1928eadda4144893ab653a66391db44cd5c1`；r17bj 的交付提交不在 r17bk 祖先链上，但该交付提交与共同基线的文件树完全相同 |

远端两次核对均为上述 r17bk 提交；它目前是本次 branches 列表中的新增交付候选，
尚未由用户确认为实际合并目标。老板 `main` 仍为旧提交 `b58c82853955cbb4632c69e4f6671f6d75ac3597`，
不能代替交付分支。r17bk 相对 r17bj 新增 4 个提交、28 个文件变化；新增行主要是回归测试。
没有前端、内嵌资源、数据库迁移、Dockerfile 或 Go 依赖清单增量。

### 新增及改变的行为

| 主题 | 源码变化与实际影响 | 初步建议 |
| --- | --- | --- |
| 已存账号统一刷新 | 新增 `OpenAIOAuthService.RefreshStoredAccount`，管理员单个/批量刷新、OpenAI 专用账号刷新、CRS 同步后的刷新进入已有共享锁；锁覆盖上游请求及持久化，竞争者复用新结果。CRS 对仍新鲜的令牌不主动轮换，持久化后不再重复写入 | 采用；验证直连、代理、TOTP 不丢失及既有账号设置保持 |
| 不可恢复的授权失效 | 401 处理、恢复任务、救治种子及刷新路径统一识别撤销、refresh token 重用/失效、会话终止等原因；停止用该代凭据自动恢复，要求重新授权。普通 access token 到期仍可恢复；刷新端点明确返回 token_expired 则按终止处理 | 采用；这不是封禁账号，也不是把所有 401 都永久停用 |
| 迟到失败隔离 | 后台刷新失败写错误或临时冷却前比较尝试时的凭据、代理、状态及调度快照；已经重新授权或被管理员改动时，旧失败不能再污染当前状态 | 采用；复用现有条件更新与调度通知，不替换本地暂停/终止规则 |
| 新探针模板准入 | 新凭据、模型或路由的请求模板，必须有一次完整转发的 2xx 响应后才允许插件自主探测；未完成、断流、失败和同代迟到成功不能提前放行。相同身份的已确认模板继续使用；重试及未确认模板回收保留 429 冷却 | 采用；首针可能推迟到一次有效种子/业务请求完成后，传输成功不代表模型质量合格或可以毕业 |
| 插件发布一致性 | 老板插件更新为 0.3.12，并增加 manifest ID/版本必须与编译运行时一致的检查 | 采用检查；本地 0.3.12 已发布且内容不同，建议新集成插件使用 0.3.13，不覆盖旧包 |
| 独立桌面重授权筛选 | `reauthorization.mjs` 增补可显式重授权的错误识别及回归 | 该工具上次已明确排除，本地文件已删除；建议继续排除，不恢复桌面工具或其发布清单 |

手动刷新还有可见边界：缺少 refresh token、已禁用或明确撤销的浏览器 OAuth 账号被拒绝，
不能通过“强制刷新”绕过；缺少 refresh token 的旧路径可能仅返回原 access token 信息，
新版会明确要求重新授权。竞争锁占用可返回 `OAUTH_REFRESH_IN_PROGRESS`，完成后再试；
配置的 Redis 锁故障时不绕过共享锁。PAT 与其他平台仍走原有各自路径。

这一改动没有把裸令牌兑换接口 `/api/v1/admin/openai/refresh-token` 纳入账号共享锁。
外部管理后台若自行使用同一 refresh token 请求上游，也不受该锁保护；不能承诺消除系统外的竞争。
若外部后台需要刷新本项目已存账号，建议使用按账号 ID 的刷新接口；本轮尚未核实外部后台的调用方式。

### 冲突及适配边界

使用 `git merge-tree --write-tree --messages` 在上述两个固定提交间预演，仅产生临时 Git 对象，
没有修改检出文件、索引或分支，没有开始实际 merge。预演报告 7 个冲突文件：

| 文件/范围 | 原因 | 建议处理 |
| --- | --- | --- |
| `.goreleaser.yaml`、`.goreleaser.simple.yaml` | 本地 Linux 启动器打包与老板含桌面 CLI 的清单不同 | 保留本地运行文件，配套更新最终插件包引用 |
| `backend/internal/service/openai_oauth_service.go` | 新共享刷新依赖与本地删除固定出口相关字段的修改重叠 | 只增加刷新依赖；保留已有账号查找字段，不重复声明，不恢复历史 IP/固定出口限制 |
| `deploy/auth-browser/reauthorization.mjs` 及对应测试 | 本地已删除、上游继续修改 | 保持删除；Linux 单次自动授权和 TOTP 存储不依赖这两份文件 |
| 插件 `README.md`、`manifest.source.json` | 新模板说明与本地判分、配置说明重叠；两边同为 0.3.12 | 合并准确说明，保留本地行为，使用新插件版本及新的签名制品身份 |

自动合并成功的代码仍需行为验收：共享刷新入口是否保留本地直连与失效代理拒绝、
人工暂停、质量分组范围、救治终止/轮次/原子毕业和双端证据；模板准入是否与暂停同步、
重新补种及严格冷却共同工作；TOTP 列不随令牌写入丢失。Wire 需从本地 provider 重新生成，
保留 Linux 启动器、TOTP、探针和救治的正式接线，不能整文件采用老板生成结果。

本地前端主题、渠道卡片、独立探针页、缓存率/TPS、密钥厂商筛选，以及账号并发/优先级
默认 5/2 和明确 0 优先级继续保留。本轮源差异没有触及这些前端文件或迁移 251。
限流继续采用老板线的严格冷却，本轮未新增每日提前复查或改变毕业阈值。

### 待对齐与验证状态

- 建议本轮只固定上述 r17bk，官方更新仍单独处理；尚待用户确认本次目标及取舍。
- 建议接受撤销后需重授权、并发刷新受共享锁约束，以及新模板等待完整 2xx 三项行为；
  保持上次排除的桌面 CLI，不用“跟随老板”覆盖个人要求。
- 建议插件递增至 0.3.13；主程序正式命名仍遵循 `v<官方版号>-<我们的版本号>.YYYYMMDD`，
  官方来源前缀和本项目序号的既有待决项不在研究阶段擅自定案。
- 已完成：远端分支身份、提交图/树差异、28 文件增量、相关调用/持久化路径、上游新增测试源码
  及本地冲突预演。没有运行候选业务测试、构建新制品、连接生产或执行真实 OAuth。
- 当前只追加本研究记录；没有 r17bk 合并结果提交，不把上游测试存在写成本项目验证通过。
  若获准实施，优先复用新增授权/刷新/模板测试，再覆盖本地暂停、终止、质量范围和 TOTP 回归，
  宿主与插件联合验收后才讨论发布部署。

## 已核对基线

| 对象 | 完整提交 / 分支 | 本轮结论 |
| --- | --- | --- |
| 本项目核对基线 | `5aba1640be0fec981bd674e34cec1278a26a64cd` | 本次整理前的提交；后续文档提交不改变下方记录的上游合并和运行代码身份，当前检出提交以 Git 为准 |
| 老板已合入基线 | `3ebcc8d41ca26e86374117f350834acee6ae6351`，`delivery/r17bg-joint-recovery-20261005` | 是本地 HEAD 祖先；合并提交 `a46f6c4f599972d752fb7c3427c309c95cf05812` 有选择性保留本地规则，不代表全部采用老板语义 |
| 老板本轮研究样本 | `df74814f90c4bdbd5032194cef0d41fda5fc719a`，`delivery/r17bi-reauth-recovery-20261007` | 从用户提供的仓库实时查得；相对 r17bg 新增 4 个提交，未合入本地，不等于用户已指定它为下次合并目标 |
| 本次计划基线 | `e145dce651239bcfd78a403b5ae78db453fcc206` | 起草计划时 HEAD，工作区干净；实施前重新记录实际合并前提交，不把计划基线当作已发生的合并 |
| 老板本次已选目标 | `a84149c1fcb22b9ce120c84240164185a455fbd3`，`delivery/r17bj-reauth-recovery-20261007` | 相对 r17bg 有 6 个提交；已按确认范围整合，具体取舍及提交见下方执行记录 |
| 官方前次研究样本 | `3040209f205472038c1ba745a1bedd2edd9053b1`，`v0.2.13` | 已有源码对照；未据此实施本轮官方合并，不能写成已完整同步至 v0.2.13 |
| 官方本轮研究样本 | `b8dece9000c68815a5b867ca5a1e6f236e173905`，`main` | 实时读取远端 HEAD；与既有研究基线 `3040209f205472038c1ba745a1bedd2edd9053b1` 的树差异仅 `backend/cmd/server/VERSION` |

老板仓库 `main` 本轮仍为 `b58c82853955cbb4632c69e4f6671f6d75ac3597`，
早于多个交付分支；不能用 `main` 名称判定最新交付。
本轮非浅克隆的本地历史与官方样本执行 `git merge-base` 没有共同祖先，不能假定
普通 rebase 或一次整树覆盖能正确吸收官方；这也不能证明最早分叉版本。

## 本轮执行记录：老板 r17bj（已部署，未创建正式 Release）

用户先确认源码整合、Linux TOTP 开发及验证，随后明确授权“上传 GitHub，然后服务器拉取并部署”。
本节保留已批准的范围、实施顺序和本次验证结果；实际提交在合并历史永久记录。
原有历史记录不删除；不另建按日期拆分的计划或进度文档。
执行目标：整合固定 r17bj 增量、保留已确认本地行为，并完成 Linux 单次自动授权、
账号 TOTP 密钥持久化及管理后台导入支持。源码验收、正式发布与生产部署分别记录。

### 范围与待决事项

- 已确认来源：`https://github.com/weix112233/sub2api-r3-duokai`，分支及完整提交见上表。
  用户明确本次只合并老板 r17bj，官方下一次单独合并，避免混合范围；官方待实施事项保持原状态。
- Git 共同基线已核实为 `3ebcc8d41ca26e86374117f350834acee6ae6351`。
  r17bi 发布提交 `df74814` 不是 r17bj 祖先；不能按标签顺序声称逐版完整合入。
  本次直接按共同基线至目标树核对，并保留历史来源映射。
- 本次增量无 `backend/migrations/` 文件变化。仍需验证运行时 SQL、事务与历史数据；
  不覆盖本地已执行 SQL/checksum，不重置已有并发、优先级、分组或调度状态。
- 老板与本地插件都使用过 0.3.11，版本号相同不代表源码相同；最终制品必须另有可区分身份。
- 用户最新确定主程序格式 `v<官方版号>-<我们的版本号>.YYYYMMDD`，日期按北京时间；
  本项目版本号具体规则和官方前缀待核定。替代此前 `v<官方版号>-YYYYMMDD.N` 建议，
  同日再次发布也递增本项目版本号；所有平台共用冻结版本，未修改实际 VERSION 或标签。

| 编号 | 待决问题 | 建议及影响 | 当前状态 |
| --- | --- | --- | --- |
| BJ01 | 固定上述 r17bj，且只做老板增量 | 合并期间不追随远端新提交，新增版本重新评估；官方下一次单独合并 | 已按固定来源整合，官方更新保持下一次单独处理 |
| BJ02 | 采用老板 r17bj 冷却及恢复机制 | 取消冷却中的每日提前复查及原 8 天上限；后续该机制继续跟随老板线，官方合并不得替换；不新增全网重置检测或手动验证恢复流程 | 已适配并回归；长期规则已更新 |
| BJ03 | Linux 单次自动授权及 TOTP 密钥持久化 | 参考 oh-my-sub2api；用户要求数据库能保存账号 TOTP，供现有管理后台导入；不另建批量导入页面，不默认扩展为密码长期保存或定时重登 | 已实现加密存储、管理员导入及 Linux 无头路径；真实登录待部署验收 |
| BJ04 | 老板新增并发上限 10000 与本地正整数规则的差异 | 草案沿用现行本地规则，不引入新业务上限；保留必要的数字类型及存储范围校验 | 保留现行规则；如要增加业务上限另行确认 |
| BJ05 | TOTP 以外的人工挑战 | Linux TOTP 能力不等于短信/邮箱/CAPTCHA 通用自动化；先参考现有有界失败和错误提示，不默认新增远程桌面 | 根据 BJ03 的具体方案再核对，不恢复此前远程接管建议为已定需求 |

Redis 刷新锁故障时停止刷新、用量查询不再清除认证错误，均列入拟采用行为。
前者会降低故障期间过期账号的可用性，但避免多实例重复消耗 refresh token；
后者影响多个平台，需要分别验证合法凭据恢复途径，不能只测试 OpenAI。
首次资格检测优先及首次同出口间隔由十分钟缩到一分钟，也必须按上游条件验证；
重复检测及 429 的十分钟间隔不放宽，不给本地普通导入新增资格门槛。

冷却机制补充核对：本次只读检查官方远端 HEAD `3f1a2ea0a760730e3bc528105c00b4ee4f23e469`
的 `ratelimit_service.go`、`account.go` 和管理 handler：官方按实际触发的窗口响应头或错误体
记录限流截止时间，无明确信息走可配置兜底，到期后该限流条件自然失效；另有手动清除限流接口。
老板 r17bj 进一步合并窗口、错误体和 Retry-After 的有效截止时间，并约束宿主/插件主动探测。
两者的 `ClearRateLimit` 均直接清除本地限流及相关临时状态，不是“验证上游恢复后再释放”的操作；
手动清除也不能声称已同步撤销插件内存冷却。先前提出的“手动验证后解除”只是建议，不是现有功能。
本次官方检查不改变已确认的老板单独合并范围，不代表任何官方提交已合入。

### 必须保留的行为

以[产品规则](upstream-integration-policy.md)及[当前实现](local-customizations.md)为权威，
本节只列验收主题，不新增一套产品规则：

- 无代理直连，显式代理失效拒绝，账号/代理身份绑定、一次性兑换及刷新并发保护。
- 普通导入立即启用；分组质量范围、混合组判断及范围外明确手动开启行为。
- 救治原组快照、人工暂停、手动终止、重新入区及旧轮次隔离；同窗双端证据与原子毕业。
- 并发/优先级默认 5/2、完整编辑入口、明确值及省略字段语义；不增加重复的并发编辑界面。
- 最终答案判分、中性结果不计失败也不计连过；Cookie 身份隔离及迟到结果保护。
- 插件配置保存错误回显、保留未展示字段；保存配置不擅自开探针或解除暂停。
- 健康列、Workspace 展示、本地文档整理和完整发布矩阵，避免被旧上游内容覆盖。

### 实施顺序与交付条件

以下为本次采用的执行顺序；步骤 0–7 的源码工作已完成，真实登录/发布/部署不在已通过项内。
每阶段先运行受影响的现有回归，最终再做一次完整检查；没有新改动或失败时不重复跑全套。

| 步骤 | 具体工作 | 完成条件 |
| --- | --- | --- |
| 0. 排除运行依赖缺口 | 定位参考项目实际安装的协议 worker 及源码/制品来源，核对可复用范围、依赖与 Linux 架构；核对现有加密组件、凭据读写与导出路径 | 有明确可执行的 Linux 登录方案和密钥存储/API 方案；需要新增服务、无法取得 worker 或改变既定行为时及时讨论；不将包装器存在当作登录可用 |
| 1. 固定基线与隔离 | 复核来源 SHA、本地 HEAD 和工作区；记录实际合并前提交；复用适合的隔离工作树或建立 `codex/` 集成分支 | 当前改动不丢失；可以准确回到合并前源码；不以旧生产版本冒充本地基线 |
| 2. 三方整合 | 建议保留上游历史进行三方 merge，逐项处理语义与文本冲突；不整文件采用 theirs；暂缓功能须同时处理入口、依赖和测试 | 每项更新标为采用、适配、保留或暂缓；干净合并的文件同样核对行为；最终方式与结果提交如实记录 |
| 3. 授权与令牌 | 整合授权身份版本、刷新锁持有者校验、缓存有效期、401 一次恢复、迟到认证错误隔离及 WS 认证代次；更新全部调用方、接口实现和测试替身 | 保留直连、代理与暂停保护；保存失败不发布令牌；请求取消、不可重放和永久失效均不盲目重试；旧 401 不污染新凭据 |
| 4. 救治与插件 | 根据 BJ02 整合宿主/插件冷却、业务 401/403 模板失效、探针代次、到期唤醒、资格优先、导入唤醒、延后补种和 HTTP 400 诊断 | 在质量分组范围内正确执行；宿主与插件限流一致；人工终止/暂停不被唤醒；中性结果不能毕业；普通导入不被额外隔离 |
| 5. 管理界面及其他修复 | 复用本地并发/优先级入口，吸收省略值及并发写入保护；代理续期/启停和缓存更新；插件配置会话隔离；用量查询与共享快照修复 | 修改单项不覆盖其他新值或调度状态；过期代理不可选；旧 iframe 响应不串会话；多平台认证错误不会被查询用量清除 |
| 6. Linux TOTP 自动授权与存储 | 支持单次授权，并提供账号 TOTP 密钥持久化及管理后台导入契约；参考 oh-my-sub2api 的 TOTP、协议执行器、代理和身份校验，优先复用现有存储/API | Linux 路径可验证；导入后可持久读取用于授权，刷新不丢失；失败不覆盖账号；明确替换/清除及脱敏保护；不复制整套后台或恢复固定 IP 门槛 |
| 7. 联合验收与收尾 | 执行下方回归和构建；重新生成前端资源及必要装配；更新现行文档与版本记录 | 通过、失败、未测分别记录；源码与内嵌前端一致；无遗留冲突标记；所有采用项有证据，暂缓项明确列出 |

步骤 3 为相关恢复和探针链路提供基础，步骤 4 必须把宿主与插件作为一个整体验收。
用户澄清 TOTP 需求后自动授权重新纳入规划。参考仓库为 `/Users/jizeguo/Developer/oh-my-sub2api`，
只读核对 HEAD、origin/master 和远端 master 均为 `0865f113d76a162ebf6507a29451932c640d30b6`。
证据入口：`account_manager/totp.py`、`account_manager/relogin/`、`account_manager/importers.py`、
`docs/CONTRACTS.md`。其协议运行时使用 Python 源码 worker，依赖 requests/curl_cffi，浏览器为回退；
这不是复制一个 TOTP 函数即可完成整个登录流程。复用方式、运行时制品和平台兼容需继续核查。
不修改参考项目或运行真实授权，不把其已有 Linux 部署当成本项目已支持 Linux 自动授权的证据。
如只是源码合并，不要求顺带完成正式发布；签名包验收或真实 OAuth 未完成时必须明确标为未测。

### 功能核对清单

下表是执行时逐项勾验的范围；不能只依据 Git 是否报告冲突决定兼容性。

| 功能组 | 本次合入或适配内容 | 必须检查的本地边界 |
| --- | --- | --- |
| 认证恢复 | 可恢复 401 刷新后最多重放一次；陈旧认证结果隔离；影子凭据归属 | 永久失效、取消、不可重放请求不盲目重试；失败不覆盖新凭据 |
| 令牌与刷新锁 | 缓存真实有效期；刷新锁持有者/租约校验；Redis 锁故障停止不安全刷新；同步共享调用方 | 保存失败不发布缓存，不重复消费旧 refresh token；覆盖共享其他平台实现 |
| 认证身份及 WS | 独立认证身份版本；普通健康更新不打断授权；WS 连接按认证代次隔离 | 身份/代理改变仍使旧结果无效；不恢复强制固定出口或历史 IP |
| 限流与恢复 | 老板 r17bj 截止时间计算、严格冷却、到期恢复；取消每日提前复查和旧 8 天上限 | 宿主和插件共同验证；到期不等于质量合格，不自动解除人工暂停 |
| 探针与 Cookie | 401/403 旧模板失效；429 保护；迟到结果隔离；到期唤醒和重复派发抑制；同一有效 Cookie 续期不重置资格年龄 | 本地账号/身份隔离、救治轮次和联合毕业证据保留 |
| 资格及导入唤醒 | 首次资格优先、导入后唤醒、批量流程收敛后再补慢种子 | 普通导入仍立即启用；显式终止/暂停不得被后台任务重新开启 |
| 请求与配置 | HTTP 400 探测请求/头部修正及诊断；显式关闭 reasoning 的 none 值保存；插件 iframe 会话与迟到响应隔离 | 最终答案判分、中性结果、隐藏参数和错误回显保留；保存不擅自开探针 |
| 账号、代理及共享读取 | 并发省略值与并发写入保护；代理续期/启停/过期筛选及缓存刷新；用量查询不清认证错误；模型映射/请求头读取不修改共享对象 | 保留 5/2 默认、优先级 0、编辑入口、健康列、Workspace 及本地调度保护 |
| Linux 自动授权和 TOTP | 适配单次登录、存储密钥与后台导入，具体契约见下节 | 不复制整套管理系统；不默认长期保存密码、定时重登或自动处理 CAPTCHA |
| 装配与资源 | 同步接口、调用方及测试替身；必要时重生成装配和前端内嵌资源 | 不把上游生成资源整包覆盖本地界面；迁移历史及 checksum 不变 |

### Linux TOTP 最小实现方案

以下为已采用的实现约束。实际路由、字段、错误和 Linux 依赖见
[授权辅助程序说明](../deploy/auth-browser/README.md)，源码及模拟集成均已验证。

1. **执行端**：沿用老板表单和现有授权会话/凭据应用流程，适配 Linux 执行器。
   先确认 oh-my-sub2api 所调用的真实 worker、依赖及可分发条件，再选择最小接入方式。
   优先复用已存在的可运行路径；不同时新建协议、浏览器、远程桌面三套登录系统。
   若需要额外常驻服务或必须调用管理后台的新接口，先给出具体依赖和部署影响再讨论。
2. **账号数据**：TOTP 归属上游账号，与本系统管理员登录的二步验证数据分开。
   优先在现有账号存储中保存加密密钥；不因增加一个字段就新建数据表。
   已有 `SecretEncryptor` 和 `backend/internal/repository/aes_encryptor.go` 可作为复用入口；
   必须核对固定密钥配置，不允许使用重启即变化的临时密钥保存长期数据。
   缺少稳定密钥时明确拒绝持久化，不能降级为明文；正式部署时核对密钥备份及恢复。
3. **导入契约**：优先扩展已鉴权的管理员账号写入接口，以明确的 Sub2API 账号 ID 关联，
   接收 `totp_secret`，兼容参考系统的 `mfa_secret` 命名；两者同时提供且内容不同则拒绝。
   密钥规范化并校验后保存；字段省略保持，非空合法值替换，显式清除采用独立明确语义，
   空字符串或无效值不得意外删除旧密钥。不能只提供数据库字段却没有后台可调用的写入路径。
   本轮以已有账号补充密钥为最小交付；不会以导入 TOTP 为由创建重复账号或清空 OAuth。
4. **读取与授权**：普通列表/详情不携带密钥；是否配置通过专用 GET 状态接口读取；通用导出和日志排除该密钥。
   页面可明确选择使用已存密钥或本次输入；已存密钥由服务端解密使用，不回填浏览器。
   本次输入不默认保存；保存/清除密钥和发起登录是独立操作，导入不自动触发登录或改变调度状态。
   自动授权仍需密码，本轮密码当次传入；只保存 TOTP 不等于具备无人值守重登能力。
5. **并发与结果**：绑定账号、代理、授权会话和凭据版本；登录完成核对真实身份后再原子应用令牌。
   刷新、重新授权、普通编辑均不得丢失密钥，也不得用旧快照恢复刚清除或替换的密钥。
   秘密不进入命令行参数或普通日志；执行器超时/取消后清理临时材料；人工挑战明确结束并提示原因。
6. **交付证据**：提供实际 API 路由、请求/错误样例、字段语义及 Linux 依赖说明，便于用户后台对接。
   用合成密钥验证导入、重启读取、并发更新、替换/清除、无权限拒绝和脱敏；
   真实 Linux 登录另行记录结果，模拟测试通过不能写成真实授权已通过。

已核查：参考仓库未包含外部协议 worker，故采用现有 Node/Chrome 的 Linux 无头路径。
实际接口、追加迁移 251、固定加密密钥及部署依赖见 [对接说明](../deploy/auth-browser/README.md)。

### 提交组织与回退

- 开始实施前保存当前两份规划文档的改动，记录实际基线；不清理用户工作区。
  建议使用 `codex/integrate-r17bj` 隔离分支，已有同名分支时先核对用途，不重置覆盖。
- 老板适配完成后形成可审查的上游整合提交；Linux TOTP 本地新增能力随后独立提交，
  避免下次官方整合时混淆来源。不能为了凑提交阶段先提交未解决冲突或不一致的装配。
- 源码阶段失败保留排查现场和已有改动，修复后重验受影响项；放弃未提交 merge 时先确认
  工作区变更归属再恢复，不使用硬重置清除其他工作。已提交并共享的变更用显式 revert 处理。
- 若需要新增数据库迁移，仅追加新文件，在隔离数据库验证升级及旧版本兼容；
  源码回退不等于数据库回退，不删除已导入 TOTP 数据来模拟回退。
- 本次交付为可审查源码、测试结果、对接契约和准确版本记录。生产发布另检查宿主/插件配套制品、
  数据与密钥备份和实际回退组合；未经部署不更新部署状态为已上线。

### 计划复核后的补充条件

- BJ03 已明确为单次授权加 TOTP 密钥持久化，供现有管理后台导入；不是二选一。
  现有账号 schema 已有 JSONB credentials，管理员创建/更新及数据导入存在 credentials 入口，
  但这不证明现有接口已有安全的 TOTP 专用契约。继续核对存储保护、导入写入/清除语义、
  返回与导出边界、刷新保留及 Linux 执行环境；是否新增迁移待方案核定，不覆盖旧迁移。
- 版本收尾：采用 `v<官方版号>-<我们的版本号>.YYYYMMDD`；正式标签前核定本项目版本号及
  可证明的官方来源前缀，并检查更新比较、预发布识别、镜像标签和回退版本识别，不把示例 0.2.13 当成已定基线。
  最小建议为本项目使用独立递增的 `r1`、`r2` 等序号，每次正式发布递增，日期按北京时间冻结；
  这是待选建议，不把老板 `r17bj` 混作本项目序号。标准 SemVer 会将连字符后的部分视作
  预发布标识，必须核对当前更新器的实际行为；不能因为显示格式正确就认为更新识别一定正确。
- 实测准备：先使用合成材料验证 TOTP、失败分类、取消及一次性兑换；真实授权时另安排安全输入和测试账号，
  不把账号密码或 TOTP 写进对话、计划、日志或仓库；原有普通授权和令牌刷新回归仍保留。
- 冷却兼容验收补充：宿主和插件同时更新，覆盖旧宿主/插件的默认行为；手动清除限流、
  进程重启、额度重置等操作分别记录对宿主状态与插件内存截止时间的实际影响，
  不将它们擅自改成新的恢复机制；与本地暂停/终止/毕业规则冲突时再讨论。
- 发布资源：只有进入签名包或发布验收阶段才核查原发布者密钥和宿主信任配置；
  缺失时说明具体缺口，不重建信任根或把未签名包当作正式制品。

### 回归与构建清单

优先复用现有测试和老板新增回归；仅补适配后出现的保护缺口，不另建测试框架。

| 验收主题 | 必测场景 |
| --- | --- |
| 授权/刷新 | 直连及有效代理；显式代理失效；健康更新不打断授权、身份变化必须打断；刷新锁竞争/过期/Redis 故障；持久化失败；过期或未知有效期；影子凭据归属 |
| 401/WS | 可恢复 401 最多重试一次；永久撤销不重试；不可重放请求不重试；取消及时退出；令牌更新后的迟到错误无效；新令牌不复用旧授权连接 |
| 救治/调度 | 质量范围 null/空/部分/混合组；范围外手动开启的原子终止；损坏原组/已删组回滚；暂停、终止、重入、关闭救治、桥失联及迟到结果；双端 15 分钟窗口 |
| 冷却/插件 | BJ02 选定策略；多个截止时间取有效限制；凭据/模板/Cookie 更新不意外清冷却；401/403 停用旧模板；400 不算降智；429/503、超时和迟到探针 |
| 管理/配置 | 新建/复制/影子/编辑/批量/列表入口保留 5/2、优先级 0、明确值及省略值；配置未加载不得覆盖；隐藏字段和探针开关保留；插件切换、关闭、保存失败 |
| 代理/跨平台 | 代理续期和启停刷新调度缓存；身份变更保护；用量成功不清认证错误；实际凭据恢复仍有效；共享模型映射/请求头读取无竞态 |
| Linux TOTP 授权及持久化 | TOTP 时间边界、无效密钥、身份不匹配、取消/超时、代理变化和错误脱敏；管理后台导入后重启仍保留，刷新不丢失，省略/替换/清除与鉴权、响应/导出保护；导入不自动授权，人工挑战有界结束，普通授权及刷新不受影响 |

仓库根目录的已存在入口（执行时采用隔离数据库/Redis，不连接生产）：

```sh
make -C backend test-unit
make -C backend test-integration
pnpm --dir frontend lint:check
pnpm --dir frontend typecheck
pnpm --dir frontend test:run
make build
```

另在 Cookie Pin 模块执行 `go test ./...`，按变更范围对插件及宿主授权/救治路径运行
`go test -race`；运行普通授权、选定 Linux TOTP 路径及 UI Bridge 回归，模拟与真实授权结果分开记录。
现有根目录 `make test` 只包含部分前端回归，不能替代上面的完整前端测试。
发布前按插件 README 用真实安装器/RPC、现有信任配置及本地模拟上游验收签名包；
缺失签名资源或真实 OAuth 条件时报告具体未测项，不能改成生产允许未签名来过关。

### 暂停讨论与完成边界

- 新发现冲突涉及用户规则、目标平台、计费/权限/历史数据、迁移或新增基础设施时，
  先说明触发条件、影响及可选处理，再询问；不将推荐项自动变成决定。
- 测试失败先定位并处理范围内缺陷；原有失败、环境缺失与本次回归分别记录，不能以历史通过替代。
- 完成源码整合后，提供实际差异、各项取舍、验证结果和剩余风险；更新本页及发生变化的功能文档。
- 若后续要求发布，遵循完整五平台制品、独立版本、签名/hash 和发布验收；若要求部署，
  另核对实际目标、配置、备份和前一可用宿主/插件组合，记录上线及回退证据。
  原计划不包含这些执行授权；后续用户已明确授权推送、生产迁移及部署，执行事实追加于下方。

当前执行记录：分支 `codex/integrate-r17bj`；业务合并前提交
`df12250e914e7db08d69fa9c4e98d554919f23ba`（保存方案，前一提交为 `e145dce651239bcfd78a403b5ae78db453fcc206`）。
三方合并提交 `8f68d943568343bd9eeb2944269a260af059c060`，第二父提交为固定 r17bj 来源。
Linux/TOTP 独立扩展提交：`9b42eda418e56cf4a9ee093610e3170b3fcbb4ea`，已随下方部署提交上线，未创建正式 Release。
保留本地直连、代理可修改、5/2 默认、救治/质量范围和配置行为；账号绑定授权采用
一次性服务端结果以支持稳定身份版本，不要求固定出口、历史 IP 或浏览器启动证明。
不引入独立桌面重授权管理 CLI，保留其已排除状态；实际采用范围是上表的适配清单，
不是原封不动采用 r17bj 全部产品规则。官方尚未合并。

本次验证结果（使用合成凭据及隔离临时服务）：
- 后端 `make test-unit` 全部通过；仓库层 `go test -tags integration ./internal/repository` 全部通过。
  PostgreSQL/Redis 使用本机临时 Unix socket，无生产数据库连接。
- TOTP 追加迁移、持久加密、跨实例读取、别名/省略/清除、过期版本、身份变化、刷新保留、
  API 返回脱敏、未授权拒绝，以及已存密钥走完整模拟登录管线通过。
- 前端 273 文件 / 2113 测试、类型检查、lint、构建通过；内嵌前端已重建。
  构建仅保留既有大 chunk 提示。
- 授权/刷新路径竞态检测通过；Cookie Pin 全套普通测试及竞态检查通过。
- Node 浏览器辅助测试 9 项、Python 启动器/目录权限测试 21 项通过。
- Wire 重新生成并验证：探针、救治、配额事件及启动器正式接线，不再仅依赖手写生成文件。
- Linux amd64 后端交叉编译通过；这不是 Linux 上真实 Chrome 登录成功的证据。
- 源码阶段未测：真实 Linux 浏览器/上游账号挑战、线上 OAuth、正式五平台制品/签名及生产部署。
  后续部署已验证目标 Linux 浏览器运行时、插件签名及生产运行；真实账号登录、正式主程序五平台发布仍未测/未执行。
  未改正式 VERSION/标签，不声称官方 v0.2.13 已合入。

### 后续推送与生产部署：2026-10-08

- 用户明确授权 GitHub 推送和服务器拉取部署。代码先推送 `codex/integrate-r17bj`，
  服务器 `/opt/sub2api-r3-fix` 从 GitHub 获取并固定
  `040f68b6933ec034d0e3f8045a4197c7c2d6e288`，本机构建镜像。
  GitHub `main` 后续提交 `e3db10524` 已包含此部署提交；其用量表界面增量不属于本次生产镜像。
- 部署准备提交 `040f68b69`：可选 Docker 浏览器依赖及启动器，Cookie Pin 独立升级 0.3.12，
  更新签名包引用和原生验收版本。主程序采用部署标识 `0.3.0+r17bj.040f68b69`，
  正式 `v<官方版号>-<我们的版本号>.YYYYMMDD` 的具体编号仍未确定；未打正式标签。
- 北京时间 01:19:10 切换，01:27:51 验收通过。镜像 `sub2api:r17bj-040f68b69`；
  插件包 SHA-256 `9a715da8ed79251ea5a2aba3ed8f397406a7c14f6dfb777252e1c17f4afde1e8`。
  使用原有发布者密钥和服务器信任配置，未允许未签名包；插件五平台包构建/签名通过。
- 完整数据库、配置、插件备份完成。迁移 251 已执行；历史 SQL/checksum 未改变，
  PostgreSQL/Redis 容器及管理员设置保留；自动同步服务更新其独占的客户端版本缓存值。
- macOS/目标 Linux 的真实安装器/RPC/网关模拟验收、镜像及生产容器的非 root Chrome sandbox、
  服务健康、提交身份、管理员接口、前端资源、插件配置保留、TOTP 状态/鉴权均通过。
  插件启用曾因未声明宿主测试版本返回 400；依据实际原生验收使用既有确认参数后成功，失败记录保留。
- 未测真实账号 OAuth/2FA 登录、人工挑战和长期稳定性；未发布正式主程序五平台制品或 GitHub Release。
  完整镜像身份、运行依赖、沙箱配置、备份及回退说明见 [部署状态](deployment-state.md)。

参考项目最新远端提交 `70cbe4ac15709d18b3c20dab32575eb901180620` 已只读核对，
协议 worker 仍为外部安装资源；采用现有 Node/Chrome 自动登录路径适配 Linux，
参考 oh-my-sub2api 的 TOTP 校验和后台导入契约，不复制其完整管理系统或外部协议运行时。

## 缓存命中率/TPS 界面交付：2026-10-08

- 用户确认按参考截图在用户端和管理端新增缓存比例/TPS 两行徽标，并明确不显示公式；
  完成后授权合并主分支、推送 GitHub 和服务器部署。复用现有计费用量及计时字段，不改计费。
- 本地实现基线 `040f68b6933ec034d0e3f8045a4197c7c2d6e288` →
  功能提交 `e3db10524af5e6b720e041cf48a9d1c375e35856`；主分支从
  `e145dce651239bcfd78a403b5ae78db453fcc206` 快进至该功能提交并推送。
  其间 r17bj 整合和 Linux/TOTP 的来源、取舍仍以既有记录为准，不是新的上游合并。
- 65 项相关前端测试、lint、类型检查、构建及浅/深色浏览器验证通过，内嵌资源已同步。
  数据缺失、无输出或非文本请求的 TPS 显示 `—`，列默认显示并支持隐藏；不新增依赖或迁移。
- 等待独立 r17bj 部署完成后，服务器从 GitHub 拉取固定功能提交，构建
  `sub2api:cache-metrics-e3db10524`；北京时间 01:36:06 切换、01:36:18 应用验收通过。
  保持 Cookie Pin 0.3.12、管理员/插件配置、数据库和 Redis 容器；本次无后端逻辑和迁移增量。
- 首次验收读取运行进程文件遇到容器权限限制，自动回退到 r17bj；修正为相同 UID 核验后重试通过。
  两次切换均先阻止新请求并等待在途计数归零，失败及回退证据不删除。
- 追加检查发现初始构建使用默认 Alpine 3.21，意外降低 Node/Chromium 版本。以已核验的原
  r17bj 镜像为基础、仅替换同一程序，生成 `sub2api:cache-metrics-e3db10524-runtime`；
  01:43:24 排空后切换、01:43:32 验收通过，保留 Alpine 3.23.6/Node 24/Chromium 149。
  隔离镜像和生产容器的非 root 浏览器沙箱启动、公网及真实流式调用重新通过；保留中间镜像记录。
- 服务器/公网前端资源、健康、鉴权、用量字段、运行二进制摘要及插件状态通过；
  真实 `gpt-5.6-sol` 流式请求终态完成并输出 `OK`。未新增真实 OAuth/2FA 或全模型验收，
  未发布正式标签或 GitHub Release。镜像摘要、回退目标及证据目录见 [部署状态](deployment-state.md)。

## 已核实的合并历史

日期为北京时间的 Git 提交时间；以下合并的父提交和祖先关系已在本轮核实。
“合入”说明来源历史已纳入，具体行为仍受个人要求及当次选择约束，不表示上游全部功能原样采用。

| 日期 / 来源 | 来源版本、分支及完整提交 | 本项目合并前 → 合并结果 | 采用范围与保留差异 |
| --- | --- | --- | --- |
| 2026-10-04 / 老板版 | r17bf，`delivery/r17bf-signed-20261003`；`09fcc215be5279694ff83c15bb4e6938d0b0ec68` | `59bbbaa2db5a2c31aa59bda3954ef396919b3363` → `c832c118ff7dd88a3f0d77f80563f36ba035f389` | 合入 r17bf，保留直连 OpenAI OAuth；后续救治修复继续进入 r17bg 集成，不能把第一次合并当作全部修复已经完成 |
| 2026-10-05 / 老板版 | r17bg，`delivery/r17bg-joint-recovery-20261005`；`3ebcc8d41ca26e86374117f350834acee6ae6351` | `e521d14dd3d7f77cab445d39225cc12a2403a805` → `a46f6c4f599972d752fb7c3427c309c95cf05812` | 合入联合恢复、刷新快照及审计脱敏；保留本地救治修复、直连/代理、人工暂停及终止规则；未采用强制固定出口、原登录 IP 和授权证明门槛；插件当次集成为 0.3.9 |
| 2026-10-08 / 老板版 | r17bj，`delivery/r17bj-reauth-recovery-20261007`；`a84149c1fcb22b9ce120c84240164185a455fbd3` | `df12250e914e7db08d69fa9c4e98d554919f23ba` → `8f68d943568343bd9eeb2944269a260af059c060` | 三方整合令牌/刷新锁、身份版本、严格冷却、插件模板/配置、资格唤醒、并发/代理修复；保留本地直连、暂停/终止、质量范围、5/2 默认及中性判分。排除强制固定出口、原 IP 及独立桌面重授权 CLI；Linux/TOTP 为后续独立本地扩展 |
| 2026-10-08 / 本地扩展 | 参考 oh-my-sub2api `70cbe4ac15709d18b3c20dab32575eb901180620` 的导入约定；无额外上游 merge | `8f68d943568343bd9eeb2944269a260af059c060` → `9b42eda418e56cf4a9ee093610e3170b3fcbb4ea` | Linux 无头/直连自动授权、账号 TOTP 加密列与管理员导入/状态接口、存储密钥登录及审计脱敏；追加迁移 251，历史 SQL/checksum 不变；已随后续部署提交上线 |

证据为上述 Git 合并提交及其两个父提交；r17bg 的具体取舍另见
`git show a46f6c4f599972d752fb7c3427c309c95cf05812:docs/r17bg-integration.md`。
这些是历史事实，本轮没有重跑历史测试或重新部署。

历史边界：本项目最早可定位的个人修改 `59bbbaa2db5a2c31aa59bda3954ef396919b3363`
直接基于老板提交 `b58c82853955cbb4632c69e4f6671f6d75ac3597`；这是继承基线，不另编造一次合并。
更早的官方功能吸收尚未建立“来源提交 → 本项目落点”的可靠映射，标为待核实，不能据版本名补写。
老板 r17bh（`a81ff99f39ece4b68a0d04136641b5db2bb16e83`）历史已随 r17bj 合并纳入。
r17bi 发布提交 `df74814f90c4bdbd5032194cef0d41fda5fc719a` 不是当前祖先；相关能力以 r17bj 目标树适配，
不按标签顺序宣称逐版完整采用。本项目旧同名发布仍不等于当时合入该老板版本。

## 本项目已记录的运行版本

这是代码与制品身份的简要历史，不代表现在仍在运行；当前环境快照见[部署状态](deployment-state.md)。
历史行日期来自历史记录；2026-10-08 行为本轮连接生产执行并核验。

| 部署日期 | 本项目版本 / 运行代码 | 与上游合并的关系 |
| --- | --- | --- |
| 2026-10-06 | `sub2api:r17bg-88d8702`；`88d8702cb0a0e63660e45186b77e508cf47aefa5` | 基于上述 r17bg 合并，追加本地迁移兼容与结构修复；不是另一轮上游合并 |
| 2026-10-07 | `sub2api:r17bh-70326f6`；`70326f6b6c673a39eb270f7db561d84da5ffcd2c`；Cookie Pin 0.3.11 | 追加本地质量调度范围、账号控制等修改；并未合入老板 r17bh |
| 2026-10-08 | `sub2api:r17bj-040f68b69`；`040f68b6933ec034d0e3f8045a4197c7c2d6e288`；Cookie Pin 0.3.12 | 固定老板 r17bj 三方整合及 Linux/TOTP 本地扩展；保留本地规则；官方仍未合并 |
| 2026-10-08 | `sub2api:cache-metrics-e3db10524-runtime`；`e3db10524af5e6b720e041cf48a9d1c375e35856`；Cookie Pin 0.3.12 | 在 r17bj 基础上增加两端用量表缓存命中率/TPS；无后端逻辑、数据库迁移或插件增量 |
| 2026-10-08 | `sub2api:frontend-ui-d2968f848`；`d2968f8481ddafc45c2d724bc0baf589d4a4f1c9`；Cookie Pin 0.3.12 | 选择性适配 kiss-kedaya 的前端视觉、渠道卡片和独立探针页；保持原后端业务、插件及 V2 配置 |
| 2026-10-08 | `sub2api:ui-alignment-5fcbcb5f9`；`5fcbcb5f9d7202cbcde9c2210a370db4928514ec`；Cookie Pin 0.3.12 | 第二轮对齐仪表盘、密钥、使用记录及渠道卡片细节，修复深色白底白字；原配置和业务保留 |

## 后续记录要求

- 同一个文件记录老板、官方及本项目的版本关系；不按分支或日期另建一套文档。
  记录本项目实际评估、选择、合入和发布的版本，不复制上游全部发布日志。
- 每次更新先固定来源仓库 URL、分支/标签与完整提交，以及本项目合并前提交；记录用户确认的
  范围和处理方式。研究、已确认待实施、部分移植、已合入分别标注，不能互相替代。
- 完成后记录日期、合并方式（merge / cherry-pick / 手工移植）、本项目结果提交或提交范围，
  以及采用、保留、不采用和暂缓的内容。部分移植必须列出实际来源提交/功能，不能记成整个版本已合入。
- 同次吸收两个上游时分别记录来源，关联同一本项目结果；个人修改也以提交及规则条目关联，
  不从来源版本号推断是否保留。验证结果写明通过、未测和失败；部署后补制品身份及部署证据。
- 已完成记录只追加，不用新基线覆盖；发现错误需注明更正，回退或撤销也追加记录。
  当前有效行为以产品规则和当前实现为准，旧记录不恢复已被用户修改的要求。

## 已核实的具体分歧

| 主题 | 来源差异 | 本项目处理 / 状态 |
| --- | --- | --- |
| 默认并发 | 老板 r17bi 的 `LocalAccountConcurrency=50`；本地为 5，优先级默认 2 | 保留本地明确值可编辑及 5/2 默认，已实现；不能整文件换回老板强制 50 |
| 质量范围与允许调度 | 本地已有分组质量范围、混合组宽松判断和范围外明确手动开启；老板新资格及恢复流程需要适配 | 保留现行规则及原子救治终止；普通保存不启用停调账号，人工暂停和代理校验不绕过 |
| OAuth 出口 | 老板保留原登录 IP/固定出口限制；本地允许无代理直连 | 保留本地产品规则；并发快照、身份及令牌保护仍需要 |
| 自动浏览器授权 | 老板 r17bi 新增密码/TOTP 自动流程，r17bj 仍只有 macOS 启动器 | 已适配 Linux 单次授权及后台 TOTP 加密导入，保留普通授权；真实 Linux 登录待验收 |
| 401 恢复 | 老板 r17bi 增加受条件约束的刷新及一次重试，并隔离陈旧认证失败 | 已适配；保持人工暂停、终止、代理及请求不重复输出的约束 |
| 插件探针 | 老板新交付增加 429/503 Retry-After 冷却、到期唤醒、HTTP 400 诊断及探针请求头修复 | 已适配；保留本地判分、终止名单、配置保存及联合毕业规则 |
| 插件版本 | 本地和 r17bj 源码均使用过 0.3.11 | 两条线版本号不可直接比较；本地更大不表示已经包含老板新修复。发布须绑定源码提交、包 hash 与宿主验收 |
| 救治阈值 | 老板样本 README 写默认六次，实际常量与本地均为三次 | 以源码默认及环境显式配置分别核对；没有凭 README 改产品阈值 |
| 分组模型名单 | 本地用于展示；官方启用后限制调用并迁移旧列 | QD01 已在本轮工作区实现；逐候选准入、兼容迁移，尚未部署 |
| 充值赠金返利 | 本地无官方活动赠金字段；官方从返利基数扣除活动赠金 | QD03 已在本轮工作区实现；赠金剔除，历史账单不重算 |
| 删除 Key 后结算 | 官方仅跳过已删除 Key 的专属计数，继续其他结算 | 本轮工作区已适配并通过结算回归，尚未部署 |
| 批量图片优先级 | 旧专题对照发现本地数字大先，官方数字小先 | 已按官方 `d2c2b46c9e28dae24c60771bf8c107e17a8122e1` 修正为小先，保持保存值、同级 ID 和资格过滤；本地回归见实施结果 |
| API Key 数量 / 创建频率 | 历史记录 D03 采用官方 200 / 60 | 本轮工作区已实现 200/60；第 200 个允许创建，各配置 0 不限制 |
| 在途余额预占 | 历史记录 D04 采用官方方向 | 本轮工作区已实现并覆盖跨套餐释放/结算；不是严格零透支保证 |
| 平台限额取消后重设 | 历史记录 D09 采用官方从零计数 | 本轮工作区已适配；只清空全部限额时删除，quota_id 阻止旧代快照回写 |
| 插件 HostService | 官方增加账号目录、身份和 KV 服务，本地还有救治状态桥 | 本轮工作区已实现；主动账号范围限当前绑定/灰度，通用元数据去代理密码 |
| 数据库迁移 | 官方新增迁移与本地 232–250 号段有重号及含义冲突 | 不能覆盖旧 SQL/checksum；选定目标后按依赖分配新迁移并验证历史数据 |

## 证据入口

- [老板研究样本](https://github.com/weix112233/sub2api-r3-duokai/tree/df74814f90c4bdbd5032194cef0d41fda5fc719a)：
  `backend/internal/service/account.go`、`openai_rescue_lane.go`、`openai_unauthorized_recovery.go`，
  `deploy/auth-browser/README.md` 及 `deploy/codex-lb-cookie-pin/`。
- [官方研究样本](https://github.com/Wei-Shaw/sub2api/tree/b8dece9000c68815a5b867ca5a1e6f236e173905)：
  `backend/internal/service/group_model_allowlist.go`、`payment_recharge_bonus.go`、
  `backend/internal/server/middleware/group_model_allowlist.go` 及 `backend/migrations/`。
- 官方充值优惠于 2026-10-01 加入：[赠送阶梯](https://github.com/Wei-Shaw/sub2api/commit/1b1039f4f)
  及[折扣模式](https://github.com/Wei-Shaw/sub2api/commit/1aa34d478)，已包含在 v0.2.12、v0.2.13。
- 本地实现入口与已有回归见 [当前实现与回归入口](local-customizations.md)。
- 历史 D03/D04/D05/D07/D08/D09 来自本地未提交的 `upstream-sync-decisions-20261006.md`
  及对应专题。其决策已提取；旧实施计划、估算和“全量完成”表述不构成当前授权或验收。

## 较早研究的未覆盖范围

以下保留较早研究边界；官方 v0.2.15 本轮验证及未测项见本页首节。
当时重点核对现有决策、老板 r17bg 后的新增变化，以及官方模型准入和返利路径。
不是全仓逐函数审计，也没有运行候选业务测试或连接生产核验。
官方模型目录/价格、其余 OAuth/调度、前端订阅/账号管理、usage 清理和异步队列等，
仍需在用户指定实际合并目标后按相关调用链检查。没有发现冲突的证据，不等于已证明无冲突。

## 每次同步如何更新

1. 用户提供来源网址/分支后固定完整提交，核对来源和本项目是否发生变化。
2. 优先保留用户个人要求；汇总新版内容、实际冲突、适配方式和依赖，供用户确认。
3. 用户确认更新内容并说明如何处理后，按指定范围实施；无冲突采用最新版不等于自动实施授权。
4. 产品选择更新规则文档；实施状态更新本页；代码说明更新对应功能文档。
5. 合并完成后更新当前基线及状态，同时追加合并历史；发布时追加本项目版本记录。
   保留过去的来源与结果映射，不另建按日期分裂的计划/完成总结。

## 前端视觉适配与探针独立页

2026-10-08，用户在对齐范围和最终复核后明确授权按计划实施。本轮为选择性视觉适配，
不是合入参考项目全部版本。用户随后明确授权合并主分支、推送 GitHub 并部署服务器；
源码与内嵌资源已快进合并 `main` 并推送，生产切换及验收已完成，见下方记录。

### 来源与本项目身份

- 用户指定视觉来源：`https://github.com/kiss-kedaya/sub2api`，研究时固定默认分支 `main`
  提交 `eb4d4d86e7d3725e3514e6e89512b5298f99155c`；没有整仓 merge 或替换依赖锁文件。
- 参考演示：`http://51.222.42.218:17777/home`。只读查看首页、登录、模型广场，以及用户登录后
  的渠道状态卡片；未核实演示服务器的实际提交身份。
- 规划基线为 `79787330b9a9e82277aa877558be17f2de20c138`；实施前重新核对的实际 HEAD 为
  `ef888d3b54f61b0ceab1a7ce4d27826861e18db9`。实施分支 `codex/frontend-channel-style`。
  实施开始时已有本轮规则与计划文档的未提交改动，予以保留并更新为本记录。
- 结果提交：`d2968f8481ddafc45c2d724bc0baf589d4a4f1c9`，从上述实际基线快进合并至
  `main` 并推送 GitHub；没有整仓合入参考历史。未创建正式版本标签或 GitHub Release。

### 实际采用与保留

| 范围 | 本轮结果 |
| --- | --- |
| 共享主题 | 复用现有 Tailwind、布局和控件，调整为蓝色强调、炭灰深色背景、细网格及简洁边框；覆盖首页、认证、用户端与后台，支持现有主题偏好及减少动效设置 |
| 普通页面 | 保留布局、操作流程、品牌配置、精简/自定义首页、菜单与功能开关；仅共享样式和必要局部外观调整；修正首页终端装饰的窄屏裁切 |
| 用量表 | 原共享组件未改动，紫色缓存率、青色 TPS 的公式、精度、适用条件和无公式提示要求保持原样 |
| 渠道状态 | V2 默认平台/分组卡片，含倍率、区间缓存率/可用率/首 Token P50 和有缺口的彩色时间线；单组平台集中紧凑排列，窄屏单列 |
| 详细分析 | 保留原 V2 分析组件；显式入口往返、旧查询链接及浏览器历史保留时间范围/筛选；V1 页面和主动探测行为保持原样 |
| OpenAI 降智探针 | `/admin/openai-downgrade` 独立管理员页，菜单为账号管理下一项的同级入口；复用现有统计组件与 GET 接口，旧运维页保留轻量链接 |
| 暂不采用 | 渠道质量检测历史、降智记录和作品预览，以及参考工单、画布、支付流程、推广内容、后端和主题框架 |

渠道卡片采用本项目所选区间汇总口径，不复制参考版最近一桶口径。普通用户接口会脱敏请求数、
样本数和缓存分母，卡片结合服务端健康状态与非空延迟判断可用指标；未知状态显示 `—`，
有效零缓存仍显示零。时间线复用原矩阵的窗口生成逻辑，按真实时间戳填充中间及尾部缺口。
保留角色范围、覆盖不足/回填/过期提示和请求错误；切换范围或离页取消旧请求并清理定时器，
隐藏页面暂停轮询，不请求未打开的详细分析标签数据或质量历史接口。

探针页沿用现有管理员权限及监控开关，展示近 24 小时、最多 200 个账号/最近 100 条事件；
60 秒刷新并提供手动刷新，处理关闭、空数据和失败状态，加载失败不显示虚假零概览。
只迁移展示入口，不触发真实探针，不改变判分、启停、调度、救治或插件保存语义。

### 本次验证与边界

- 修改前基线：前端 lint、类型检查及 273 文件 / 2,139 项测试通过。
- 修改后：前端 lint、类型检查及 276 文件 / 2,157 项测试通过；随后仅调整卡片排列与首页
  窄屏宽度，卡片定向回归再次通过，最终构建重新生成静态资源。
- `make build` 完成前端及 `embed` Go 后端构建。首次后端构建因 PATH 找不到 Go 失败；
  使用机器已有 `/tmp/go/bin`（Go 1.27.0）后通过。已有大分块与 Browserslist 提示未顺带重构。
- `go test -tags=embed ./internal/web` 通过；在原 SPA 测试中补入渠道卡片、详细分析和探针
  直达路由，同时运行静态资源服务测试。使用隔离的 Gin 测试请求，不依赖生产数据库。
- 浏览器使用本机只读模拟 API，拒绝非 GET 请求：核对桌面/390px 窄屏、浅深色、渠道卡片、
  详细分析往返及浏览器前进后退、管理员探针页、两端用量徽标、账号列表/编辑弹窗、
  手机菜单、首页和登录/注册入口。渠道窄屏无页面横向溢出；模拟用量显示 90.00% 和 80.0 t/s。
- 新回归覆盖普通/管理员接口范围、旧路由兼容、数据脱敏后的指标、缺口时间线、键盘详情、
  请求失败重试、过期响应、离页清理及探针权限/关闭状态。现有支付、账号、插件和认证回归
  随完整前端测试执行，但不等于真实业务端到端验收。
- 未逐页穷举浏览器场景，未验证真实支付和插件 iframe 内部页面；未开启主动探测、修改
  后端业务、数据库或监控模式。实施阶段采用模拟接口，实际生产验证见下节；已核对生产
  原配置为 V2。产品在 V1 时仍显示原界面，不能为展示效果擅自切换。
- `backend/internal/web/dist` 与源码配套更新；随后用户已明确授权主分支推送及生产部署，
  执行结果如下。正式版本标签和 GitHub Release 未创建。

### 主分支与生产部署

- 2026-10-08，`main` 从实施基线快进至 `d2968f8481ddafc45c2d724bc0baf589d4a4f1c9`，
  已推送 `jzg-lab/sub2api-r3-fix`。服务器从 GitHub 获取同一提交，使用提交中的已验证前端
  资源构建 Linux amd64 程序，并通过原生内嵌资源测试。
- 以旧生产镜像为运行环境，仅替换程序，产物 `sub2api:frontend-ui-d2968f848`，
  镜像 `sha256:94f4e54aef94630e19712b29c03a5faee48f85b8e433b7d13de7219773b1dd13`，
  二进制 `41bef3b4d9d129174284ad126330d7f118c8c02408561b51c0009b849fefb3d9`。
  部署版本 `0.3.0+r17bj.d2968f848` 仅作此次运行标识，不代替尚未冻结的正式版本命名。
- 北京时间 02:58:02 暂停新请求，等待在途计数从 6 归零；03:02:25 正常停止/切换，
  03:02:33 应用验收通过并恢复入口。无强制终止、无本轮回退；Nginx 配置恢复一致。
- 生产本来已启用 V2 与运维监控，新渠道卡片及探针页直接沿用；管理员设置、插件配置、
  Compose/config 和数据库/Redis 容器身份保持不变，Cookie Pin 0.3.12 健康。
- 固定提交与运行文件摘要、公网 16 个关键资源、深链接、渠道/探针接口、鉴权和两端用量
  指标通过；实际 `gpt-5.6-sol` 流式调用终态 completed、返回 `OK`。生产浏览器确认
  自定义首页保留及新版登录页；未进行登录后的生产编辑、付款或真实 OAuth/2FA 验证。
- 回退镜像仍保留 `sub2api:cache-metrics-e3db10524-runtime`。本轮证据目录
  `/opt/sub2api-backups/releases/frontend-ui-20261008-d2968f848/`；完整快照、直接回退办法
  与历史证据入口见 [部署状态](deployment-state.md)。后续仅文档提交不改变运行代码身份。

## 用户页面第二轮视觉对齐

2026-10-08，首轮部署后用户追加截图，要求继续对齐渠道卡片细节、API 密钥、仪表盘及
使用记录 UI；实施中另行报告深色渠道卡片白底白字，纳入本轮修复。

- 视觉来源仍固定为 `https://github.com/kiss-kedaya/sub2api` 的
  `eb4d4d86e7d3725e3514e6e89512b5298f99155c`，结合用户截图与已登录演示页面比对。
  演示服务器的实际提交仍未核实，没有更新来源提交、整仓合并或替换依赖。
- 本项目实施前提交 `10d47602ae699008cabe67e582ec7888cf7b943e`，实施分支
  `codex/frontend-ui-alignment`；结果提交 `5fcbcb5f9d7202cbcde9c2210a370db4928514ec`。
  用户明确授权合并、上传和部署后，已快进合并 `main`、推送 GitHub 并部署该提交，详情如下。
- 仪表盘采用编号标题、余额/累计用量、快捷操作、紧凑今日指标/模型摘要及全宽趋势；
  总量/Token 明细切换复用现有趋势数据，原模型图表和完整表格通过原生 details 保留。
  保留精简模式、累计/今日/所选区间的原有含义、平台配额、其他差额和最近使用。
- 密钥及使用记录调整标题、筛选工具栏、统计和图表分区；原接口、数据获取、筛选、
  列设置、导出、密钥操作及权限不变。页面专用样式限制在这三个用户页面。
- 渠道卡片对齐边框、分隔、指标间距和薄荷绿/黄/红时间线；短条按原总体状态定高并
  底部对齐，未知槽与失败状态区分。区间汇总、首 Token P50、缺口和详情提示保持原样。
  深色故障源于 Vue scoped CSS 的 `:global(.dark)` 写法丢失后续选择器，改为正常祖先
  选择器；浏览器确认全部卡片应用炭灰渐变，文字恢复对比度。
- 紫色缓存命中率、青色 TPS 的计算、精度和无公式提示要求保持原样；V1、详细 V2、
  独立探针页及其业务不变。未接入画布、智能路由、TTL 或质量历史等参考后端功能。

本轮验证：

- 初步布局完成后的全量前端测试 276 文件 / 2,157 项通过；新增 3 项数据保留/总量切换
  回归后，相关 6 文件 / 71 项通过，涵盖仪表盘、趋势、时间线、密钥、使用记录和共享徽标。
- 类型检查、最终 lint 与前端构建通过；最终构建已重新生成 `backend/internal/web/dist`。
  现有大分块和 Browserslist 提示未作无关重构；`go test -tags=embed ./internal/web` 通过。
- 浏览器使用本机模拟 API，1440px 桌面与 390px 手机检查仪表盘、密钥、使用记录及渠道卡片；
  手机页面均无横向溢出。核对浅/深色卡片和仪表盘、图表明细切换、完整模型表、日期选择、
  密钥弹窗，以及缓存率 90.00% / TPS 80.0 t/s 的保留。预览只提供读取接口（含读取批量
  用量的 POST），拒绝业务写入。本地阶段未进行生产编辑、真实调用、付款或部署验证；
  后续用户授权的部署验收单列如下。

### 第二轮主分支与生产部署

- 从 GitHub 固定提交构建 Linux amd64 程序，使用已提交的前端静态资源；原生
  `go test -tags=embed ./internal/web` 和构建通过。镜像以原生产运行环境为基础，仅替换程序。
- 新镜像 `sub2api:ui-alignment-5fcbcb5f9`，身份
  `sha256:0d8b7a98f736b02511c6747b2140cbffda74a15bb8292ad7467ff05f471d881d`；
  二进制 SHA-256 `b38eb1bab3c1ae9704dd6eb2168be02b7c88fdcf17ab369a208c0d38925f3383`。
  宿主版本 `0.3.0+r17bj.5fcbcb5f9` 仅为部署标识；未创建正式版本标签或 GitHub Release。
- 北京时间 04:06:36 暂停新请求，在用及排队计数均为零；04:06:37 正常停止/切换旧应用，
  04:06:45 应用验收通过并恢复入口。退出码 0，无强制关闭、排空超时或回退；Nginx 配置
  与备份逐字一致。`.env` 除镜像绑定外不变，管理员设置、Compose、config、插件配置哈希及
  数据库/Redis 容器身份不变；Cookie Pin 0.3.12 健康，V2/运维监控沿用原设置。
- 构建产物、容器文件及运行进程摘要一致；公网七个直达路径和 19 个关键 JS/CSS 与固定
  提交一致，入口 `/assets/index-CxvIi8MB.js`。渠道、探针 GET、鉴权、两端用量字段与
  缓存率/TPS 资源通过；一次实际 `gpt-5.6-sol` 流式 Responses 请求 completed，输出 `OK`。
- 生产登录后逐页交互、真实支付、账号编辑和 OAuth/2FA 未测；页面交互和手机布局使用前述
  本地模拟验收，不混作生产登录验收。本轮未修改后端业务、迁移和浏览器安全配置。
- 证据目录 `/opt/sub2api-backups/releases/ui-alignment-20261008-5fcbcb5f9/`，保存构建、排空、
  切换、配置哈希与公网/调用验收。直接回退镜像为 `sub2api:frontend-ui-d2968f848`；完整快照
  见[部署状态](deployment-state.md)。后续文档提交不改变运行代码身份。

## 密钥厂商分类筛选

2026-10-08，用户提供创建密钥和已有密钥切换分组的截图，要求两处提供相同的四类厂商筛选。

- 本项目实施前提交 `bb6fc004246c7eb129b6494f36b8825afe284986`，分支
  `codex/key-provider-filters`。实施验证完成后，用户明确授权合并主分支、推送 GitHub 并部署；
  结果提交 `31856a79f343f4746922559596d08f16cabff195`，已从上述基线快进合并至 `main`、
  推送并部署，实际证据见下节。
- 视觉依据为用户本次截图；参考仓库仍固定 `eb4d4d86e7d3725e3514e6e89512b5298f99155c`，
  未升级来源或整仓合并。核对本地改版前后及该参考提交的 `KeysView.vue`，没有四类卡片实现；
  不能将缺失归因于此前样式隐藏，也未核实截图所在演示服务的源码提交。
- 创建/编辑和列表内切换分组复用同一筛选组件及分类函数，提供 Anthropic、OpenAI、国产模型、
  其他，保留全部分组与文字搜索；国产类兼容名称含“国产”的旧 OpenAI 协议分组，详情见
  [当前实现](local-customizations.md#密钥厂商分类筛选)。不增加依赖、后端接口或数据库字段。
- 切换分类仅过滤可选分组；表单清除被隐藏的草稿选择并沿用必选校验，列表只在点击具体分组
  时保存原分组 ID。没有引入智能路由、Anthropic TTL 或修改权限、路由、计费。
- 类型检查、lint、相关 2 文件 / 13 项测试通过；回归覆盖四类映射、全部恢复、编辑保留初值、
  隐藏草稿校验、分类叠加文字搜索、过滤不保存、具体选择更新及重开重置。
- 前端构建与 `go test -tags=embed ./internal/web` 通过，已重新生成
  `backend/internal/web/dist`；保留已有大分块与 Browserslist 提示，未作无关重构。
- 浏览器使用只读模拟 API：1440px 深色桌面检查创建和切换菜单，390px 浅色窄屏检查两处布局、
  键盘选择及溢出。切换菜单宽 374px、左右各留 8px，创建窗口和页面无横向溢出；未对生产
  密钥执行创建或分组修改，不以模拟验证代替实际部署验收。

### 厂商筛选主分支与生产部署

- 服务器从 GitHub 固定提交 `31856a79f343f4746922559596d08f16cabff195` 构建 Linux amd64
  程序，使用提交中的前端资源；原生 `go test -tags=embed ./internal/web` 与程序构建通过。
  以原生产镜像 `sub2api:ui-alignment-5fcbcb5f9` 为基础，仅替换程序，运行环境及非 root
  Chromium 沙箱启动验收通过，未修改浏览器安全配置。
- 新镜像 `sub2api:key-providers-31856a79f`，身份
  `sha256:34eb6017bfad6a5dc612cd57ef669949016470537da6a92f2472c64909e8a8a5`；
  二进制 SHA-256 `1508968bca9f2ff8a2f47357723becfebc3091dd92c40d9bf7c289062d74b009`。
  宿主版本 `0.3.0+r17bj.31856a79f` 仅为部署标识，未创建正式版本标签或 GitHub Release。
- 北京时间 04:56:40 暂停新请求，在用与排队计数均为零；04:56:41 正常停止/切换，
  04:56:49 应用验收通过并恢复接入。退出码 0，无强制排空超时或回退，两份 Nginx 配置
  与备份逐字一致。管理员设置、插件配置、Compose/config、数据库/Redis 容器身份保持一致，
  `.env` 仅镜像绑定变化，Cookie Pin 0.3.12 健康。
- 构建产物、容器文件及运行进程摘要一致；公网 7 个直达路径与 19 个关键 JS/CSS
  均匹配固定提交，入口 `/assets/index-BW0-ycqV.js`，包含厂商筛选代码及样式。渠道/探针
  只读接口、管理员鉴权及两端用量指标通过；一次实际 `gpt-5.6-sol` 流式 Responses 调用
  completed，输出 `OK`。没有在生产创建或切换实际密钥分组，交互验证仍以前述本地模拟为准。
- 证据目录 `/opt/sub2api-backups/releases/key-providers-20261008-31856a79f/`，保存构建、
  排空、切换、配置哈希、公网资源与调用验收；直接回退镜像 `sub2api:ui-alignment-5fcbcb5f9`。
  当前环境快照见[部署状态](deployment-state.md)；后续文档提交不改变运行代码身份。

## 密钥智能路由与重连避让

2026-10-09，用户指定 `https://github.com/kiss-kedaya/sub2api`，先要求研究创建密钥的智能
路由；随后针对 Codex 五次重连反复 502，确认尽快切下一兼容分组、按实际组计费、混用余额与
订阅，并明确“按这个范围做”“先沿用现有超时”。完整范围见
[产品规则](upstream-integration-policy.md#密钥智能路由)。

### 固定来源与实际取舍

- 参考仓库默认分支 `main` 固定为 `4dc2e58ffbeb3533a659f2de4d020bd362cfc4a6`；
  本项目实施前提交 `b8327df8cbcb3e88280369e20b282cae97a0748b`，实施分支
  `codex/key-smart-routing`。当前改动未提交，没有结果提交；未合并主分支、推送或部署。
  开始时本文件已有的 r17bk 研究未提交改动保留，未选择或合入 r17bk。
- 参考四类厂商是筛选器，智能列表允许混选；参考测试保存 `[OpenAI, Claude, Grok]`。
  本地采用有序候选、实际协议/模型兼容和实际组计费；最多 10 组，消除参考前端“不限”与
  数据库 `position <= 10` 的矛盾。主组与列表使用本地同一行 JSONB 原子持久化，没有复制
  参考独立关联表；追加迁移 252，不覆盖已有迁移或 checksum。
- 参考 `api_key_routes.go`、`gateway_key_routes.go`、`openai_key_routes.go`、
  `api_key_route_binding.go` 提供选组/绑定思路。本地复用既有协议处理器、权限/计费和调度，
  覆盖 Messages、Responses、Chat Completions 普通/流式文本及可安全重发的 WebSocket 首轮。
  不增加参考 `cross_protocol_conversion_enabled` 开关，不改变既有协议转换默认。
- 参考 v2.0.56 的 `upstream_affinity_failure.go` 与 `repository/gateway_cache.go` 会原子
  清除失败账号的会话绑定、阻止迟到重绑，保存用户/组下失败账号 60 秒并软避让。它不是组级
  熔断。本轮没有独立移植整套账号亲和失败机制；保留本地账号排除、调度/冷却和绑定保护，
  增加密钥/端点/模型/组级 60 秒偏好，且可重试故障立即让出当前组，满足不同上游快速恢复。
- 已输出后的失败可影响下一请求，当前内容不重放；HTTP 已知响应 ID 找回原组，已有 WS
  会话不搬迁。候选逐一重新检查权限、订阅状态/窗口和模型；主组停用/撤权/订阅失效可跳过。
  用户和密钥限制仍前置执行，全局 RPM 每个请求只准入一次，原组专属 RPM 不泄漏到备用。
- 密钥 CRUD、缓存版本 23、模型清单并集/ETag、分组替换/移除/统计与前端排序配套适配。
  现有自定义模型展示不升级成白名单；Gemini 原生、图片/视频不新增跨组恢复。
- 本地通用响应头超时默认 600 秒，但 OpenAI/Codex 专用响应头超时和首语义输出超时
  默认 0（未开启）。本轮遵循用户决定不改超时；生产值未核验，不把通用值视为 Codex 上限。
  渠道 V2 汇总绿灯不当即时准入证据，未新增主动探测、收费探测或全局组熔断。
- Ent 仅保留 API Key 字段所需生成变化，排除生成器带出的无关 proxy 漂移；Wire 重新生成
  验证通过且无输出变化。没有新增业务依赖、整版本升级或移植参考其他功能。

### 本地验证与边界

- 后端修改涉及的 handler、service、repository、middleware、routes 五包完整 unit 测试
  通过；后续小修复另跑对应定向回归。覆盖安全限制、订阅资格、缓存快照和旧接口兼容。
  分组/订阅查询故障现在返回 503，不误报 403 或记录为上游故障；组 RPM 耗尽保留 Retry-After。
- 本地 HTTP 替身上游验证 12 个组合：三种文本协议 × 普通/流式 × 余额/订阅备用。
  主组 502 时跳过同组其他账号和重复重试，备用成功；账本仅对成功转发按备用组倍率 3 与
  正确余额/订阅归属记账。响应 ID 续接保留备用归属，后续五次请求优先避开坏组。
- 本地两个真实 WebSocket 测试服务验证：首个上游握手 502 后切备用完成首轮，已建立
  会话的后续轮次失败不跨组重放。typed handshake 错误纳入安全切换，客户端错误和取消保持终止。
- 定向 race 检查四包通过。隔离 PostgreSQL/Redis 上 API Key、Group repository 集成测试
  通过，覆盖迁移、旧密钥 NULL、原子创建/更新、禁用智能路由、移除/替换与缓存读取；
  Redis 偏好测试覆盖作用域、跨实例读取及过期。未接触生产数据库或 Redis。
- 全量前端 277 文件 / 2,164 项通过，最终 KeysView 13 项再次通过；类型检查、lint 与
  前端构建通过，已配套重建 `backend/internal/web/dist`。现有大分块/Browserslist 提示保留。
  内嵌资源测试与本地后端 embed 构建通过；最终错误处理修复后再次构建通过。
- 浏览器使用只读模拟接口，确认创建窗口和智能路由开关显示；跨厂商保留、排序与保存由
  KeysView 测试覆盖，桌面/手机完整交互和视觉验收尚未完成。临时预览及隔离测试服务已停止。
- 尚未验证真实供应商的故障、备用上游独立性、生产超时/Redis、客户端实际重连间隔或
  五次内端到端恢复。截图错误可能由 500/502/503/504 统一映射而来，本轮未查其请求 ID 的
  生产日志，不宣称已经确定原故障根因。兼容备用全部故障、入口失败或绑定会话不能无条件恢复。
- 只在本地测试库运行新增迁移，未部署、未改变生产监控/探测/超时。部署状态文档未更新；
  当前工作区与后续生产运行版本需分开验收。

### 后续内外层调度对齐（2026-10-10）

- 用户要求只从本项目现状梳理，未授权官方版本合并或新部署。同一客户套餐实际混有自营和
  多个供应商，因此明确修订故障顺序：先尝试同套餐内独立线路，无可用线路再换客户备用套餐。
  同一对话优先保留成功且健康的备用套餐，新对话按配置顺序；按实际客户套餐倍率和余额/订阅
  方式扣费。用户随后明确“一个账号就是一条供应商线路”，不采用新增供应商/线路标记的
  建议，也不按域名合并账号；上述顺序具体按同套餐其他可用账号执行，换套餐后仍避开本次
  已失败的同一账号。当时仅更新规则；后续本地适配见下节。
- 无可调度账号时直接尝试客户备用套餐；已发出且未报错的请求继续沿用现有等待/超时。
  源码核查发现旧 OpenAI 内层会先走管理员备用池，并可能等待临时冷却恢复最多 5 分钟；
  需与新外层衔接。此前测试证明原范围行为，不能证明新增组合行为已经正确。
- 对齐阶段仅记录需求和现状，当时未修改业务代码实现追加要求，也未运行新的业务回归。
  生产只读核验了部署镜像、监控/高级调度设置和探针聚合记录，结果见部署状态中的独立核验段；
  未触发探针、修改配置或部署本地智能路由。

### 账号近期表现与调度衔接（2026-10-10，本地未提交）

- 用户进一步要求新对话和故障切换都参考近期成功率，前端账号同步显示成功率、缓存和延迟。
  延续同一分支和基线，未引入整版本更新，没有结果提交、推送或部署。
- 本地实现 Redis 近 10 分钟分钟桶的账号文本转发统计、样本平滑和近期连续失败降权；
  接入 OpenAI 高级、旧调度及通用/混合调度。保留既有准入与优先级规则，正常会话不因
  首字慢迁移；新增批量账号页面三项展示，Wire 已配套更新 GatewayCache 注入。
- 内外层改为同套餐先换账号、再换客户套餐，同请求共享失败账号、有限总预算、全局和组
  RPM 成功准入；保留原缓存计费保护。记录显式会话的成功套餐亲和；可跨组时跳过旧
  临时可用性等待。替代上一轮“首次错误立即整组让出”的本地行为，历史记录不追改成新行为。
- 后端 service/repository/handler/admin/middleware/routes 六包完整 unit 回归通过；旧测试中
  “API Key 首字慢就逃逸”的预期按本次确认规则更新，service/admin 完整重跑通过。
  最后缓存统计与亲和偏好超时的小修改另跑相关定向检查通过，四包定向 race 通过。
- 本地 HTTP 上游矩阵扩为 24 组合（三协议 × 普通/流式 × 余额/订阅 × 同套餐/备用套餐），
  验证只向成功账号记账、保留同套餐价格或按备用套餐价格扣费；WS 首轮恢复与已有会话
  不跨组重放回归通过。另测跨套餐账号排除、总尝试上限、同组 RPM 只准入一次、套餐
  会话亲和、跳过旧恢复等待、近期表现影响新对话/故障切换、慢而健康的账号不漂移。
- Redis 测试验证多实例读取、并发原子累加、时间窗口和过期；统计排除用户错误/取消及
  强制缓存计费替换样本，批量管理接口覆盖有样本/无样本/存储不可用。
- 全量前端 278 文件 / 2,169 项通过；typecheck、lint、构建通过，内嵌前端已重建；
  web embed 测试及最终后端 embed 构建通过。仅保留现有大分块/Browserslist 提示。
- 浏览器本地只读模拟接口确认账号近期列显示成功率及样本数、缓存率和平均首字延迟。
  此预览为模拟数据，不是生产质量结果；没有运行生产迁移、探测或修改线上配置。
- 真实供应商故障、客户端五次重连窗口和生产负载仍需上线后验证；无显式会话标识时
  不承诺可靠的跨请求套餐亲和。新统计为账号级汇总，尚不按模型/协议细分，也不评价答案质量。
- 后续 Ponytail 审查用隔离测试复现三处遗漏：外层路由越过原容量三次上限、WS 上轮
  错误污染后续成功统计、模型清单查询故障被误报为 200 空清单。用户追问修复方案后已在
  同一本地分支修复：容量、首输出超时和 OAuth 429 原有限制在外层跨套餐共享，普通 502
  保留总预算；统计核对 WS 当前轮次且保留 Ops 历史；查询故障返回 503 且不生成清单 ETag。
- 先运行三个失败回归确认原问题，修复后通过；再扩展为三协议×普通/流式×容量/限流/502
  共 18 个真实 handler 组合，并覆盖首输出超时上限、模型清单的订阅查询故障与资格跳过、
  WS 400/429/503 后成功轮次的成功/缓存/延迟统计。修复后 handler/service/repository/admin/middleware
  五包相关定向 `-race` 回归（含原有路由与计费用例）通过，后端 embed 构建通过。
  本次修复未改动前端或数据库结构，未重跑全量测试、生产压测或真实五次重连验收；仍未提交、推送或部署。

### 合并与生产部署授权（2026-10-10）

用户明确授权“合并提交推送一下，然后部署”。本次范围为上述智能路由、账号近期表现、
前端展示及三处审查修复，包含新增迁移 252；不合入尚未确认的 r17bk 更新。
本地主分支和远端均核验为 `b8327df8cbcb3e88280369e20b282cae97a0748b`，
现将改动归入原 `codex/key-smart-routing` 分支后合并主分支。部署目标沿用
`account-manager` 的 `/opt/sub2api-deploy`，保留 Cookie Pin 0.3.12 和现有配置。
实际结果提交、制品身份、迁移和生产验收在操作完成后补记；此处不预先声明部署成功。

### 本次交付与追加连接池调整结果（2026-10-10）

- 已将 `codex/key-smart-routing` 的功能提交
  `66a0e5a440e4762df9d7ee96e41efa59d5a2524c` 快进合并 `main` 并推送 `origin/main`。
  合并前提交仍为 `b8327df8cbcb3e88280369e20b282cae97a0748b`；仅局部参考
  `kiss-kedaya/sub2api@4dc2e58ffbeb3533a659f2de4d020bd362cfc4a6`，不是整版本合入。
  开始时已有的 r17bk 研究稿单独保留在工作区，未纳入本次提交或实施。
- Linux amd64 从上述固定提交构建，原生 web embed 测试及浏览器沙箱检查通过。
  镜像 `sub2api:smart-routing-66a0e5a44`，身份
  `sha256:4236a7ec9ee81dcf701124c61ca6a307267d63284848b27f2c43b0d9add43509`，二进制
  `48f423164cf1ad220156ce319d1cd446ce4b8e1c9b1558310b1c3ea554e6ade9` 与实际加载程序一致。
  宿主 `0.3.0+r17bj.66a0e5a44` 仅部署标识；未发布标签、多平台包或正式 Release。
- 生产迁移 252 于北京时间 02:38:00 执行，只新增智能列表列及形状约束。迁移 checksum
  `bcf05655ec906e56630e5895430ef4f9581dbd6b01c494838cb4c7fb1573920f`，按迁移器
  `strings.TrimSpace` 后的内容计算；原始文件摘要为另一个值。第一次新验收脚本误用原始
  摘要，触发自动回退，旧服务恢复；核实后只修正验收脚本，未改迁移或库内 checksum。
  第二次于 02:41:30 切换、02:41:38 验收恢复接入。
- 上线核查发现既有应用最大/空闲连接 256/128 高于 PostgreSQL 总上限 100，短时占满
  连接；上线前已有同类日志，空闲释放后恢复。用户听取解释后明确选择应用 128、空闲 32、
  数据库 256。仅调整这两个应用环境值和 PostgreSQL `ALTER SYSTEM` 连接参数。
- 连接池调整第一次尝试虽账号/用户并发计数归零，应用仍触发默认 5 秒 HTTP 停机超时，
  脚本中止数据库修改并恢复应用。新增实际应用端口已建立连接归零检查后重试，最终
  03:06:37 切换、03:06:46 恢复入口，应用正常退出；数据库正常重启，数据卷和容器身份
  不变。读取运行值确认为 128/32/256。首次超时不能视为成功排空，原请求/停机超时未改。
- 最终程序身份、数据库迁移、管理员鉴权、Cookie Pin 0.3.12 健康、原设置和只读监控接口
  验收通过；公网七个直达路径及 21 个关键 JS/CSS 匹配提交资源。Nginx 配置恢复并与备份
  一致，TOTP、代理、插件信任及质量范围未变；没有修改客户密钥或给其自动增加备用套餐。
- 只读核验路由上线后的真实业务用量和对应四个账号的近期成功/缓存/首字延迟，详见
  服务器 `live-stats-acceptance.json`。管理员合成验收未全部通过：`gpt-5.6-sol` 与
  `gpt-6.1-sol` 最终命中账号 #13553，上游 404 明确表示该组不支持请求模型，本地映射仅含
  `gpt-6-astra`；另一次该模型请求超过 6 分钟后人工取消，扩容后使用 512 输出 token 上限
  的管理员请求也未在 180 秒独立验收限时内完成。未将这些失败/取消记为成功；未擅改线路
  模型配置。现有映射不是严格能力白名单，账号级成功率不能证明支持其他模型。
- 未做生产故障注入、压测或真实客户端五次重连演练，也未证明全部供应商/模型可用。
  本地计费矩阵与真实业务记录不能替代上述尚未通过的管理员端到端验收。
- 证据目录 `/opt/sub2api-backups/releases/smart-routing-20261010-66a0e5a44/`，含数据库备份、
  构建和验收、第一次迁移摘要误报回退，以及 `capacity-128-256/` 的配置、排空、重启和验证。
  当前快照及回退注意事项见[部署状态](deployment-state.md)；只回退程序时保留已确认的
  连接数配置，仅恢复旧镜像绑定，不用旧整库覆盖新增业务数据。

### 智能路由分组展示对齐（2026-10-10，已提交推送，未部署）

- 用户根据四张截图要求：智能路由开关与分组标题同行；已选项保留普通分组的平台颜色和
  倍率；添加备用分组展开后保留图标、说明与完整倍率展示，不简化普通单选的信息。
- 本地基线 `a5a583977`。创建/编辑共用 `KeysView.vue`，复用现有 `GroupBadge` 和
  `GroupOptionItem`，补充分组搜索提示；未更改接口、权限、保存、排序、调度或计费规则。
  已重建后端内嵌前端资源，无新增依赖或数据库迁移。
- 本次验证通过：KeysView、GroupOptionItem、Select 共 3 个测试文件 24 个用例；前端
  typecheck、涉及源文件和测试文件的 ESLint、生产构建，以及后端
  `go test -tags=embed ./internal/web`。构建仍有既有 Browserslist、分包体积等提示。
- 本地模拟接口预览已核验桌面深色、390px 手机深浅色和分组搜索展示；创建/编辑均有
  完整展示回归。未操作生产数据，未执行线上验收；首次验证时尚未提交、推送或部署。
- 工作区已有的 r17bk 研究记录保留，本次未合入其代码。
- 用户随后明确授权“合并到主分支推送，先不要部署”。当前工作区本就在 `main`，因此直接
  提交本次改动，无额外合并提交；合入前完整提交为
  `a5a583977132c17c73085e09fc070d4db220f1d5`，功能结果提交为
  `cea6849f00384212a41b3cb45022863f16054c2b`，已推送并通过远端 `refs/heads/main` 核验。
  未创建标签或 Release，未执行部署；原有 r17bk 研究和部署排查文档改动未纳入本次提交。

## 会话粘性与 OpenAI 首输出保护（2026-10-10）

- 用户已明确授权“合并的主分支。推送部署一下”。本轮为本地修复，不合入 r17bk 或其他上游版本。
  合入前本地及远端 main 均为 `b9b83dff747ef76c8faeb9ddb0af28a8b481e816`；工作分支
  `codex/routing-affinity-timeouts`，结果提交与生产制品在完成后追加记录。
- 保留健康会话账号；OAuth 拥堵沿用有限等待，API Key 优先尝试同套餐空闲账号；
  取消账号整体错误率/延迟对其他健康会话的直接驱散，显式会话的套餐失败偏好隔离。
- OpenAI 文本上游首有效输出保护普通 180 秒、high/xhigh/max 600 秒，包含响应头等待；
  空格和心跳不解除保护，客户端断线补收用量最多 180 秒。原生 Claude 超时保持原规则。
  修正明确供应商 403/模型 404 的同账号重试、映射模型冷却、跨组心跳和终态用量处理。
- 保留原有身份/指纹/会话改写、Cookie Pin、计费、权限及不可安全重放的约束；无新迁移或依赖。
  部署将同时采用已在 main 的 `cea6849f00384212a41b3cb45022863f16054c2b` 智能路由展示调整。
- 最终源码 service/handler/repository/config 四包完整 unit 通过（193.049/42.098/10.051/2.007 秒）；
  service/handler 定向 race 通过（18.241/5.163 秒），包含首输出、断线补收、心跳、终态用量、
  模型冷却及路由，另有粘性专项 race。后端构建及 diff 校验通过。
  未重跑独立数据库集成或进行生产故障注入，真实供应商的可用性不由本地测试保证。
- 生产沿用 account-manager `/opt/sub2api-deploy`，只切应用，保留数据库 256、应用 128/32
  和 Cookie Pin 0.3.12。构建、排空、验收和回退证据完成后追加；此记录不预先宣称上线成功。


### 本轮合并及部署结果（2026-10-10）

- 功能提交 `b628e0c328b72507bef8f2b128f64eb071f15906` 从 `codex/routing-affinity-timeouts`
  快进合入 main 并推送，GitHub `refs/heads/main` 完整哈希核验一致。
  合入前仍为 `b9b83dff747ef76c8faeb9ddb0af28a8b481e816`；r17bk 研究稿保留在工作区，未纳入提交。
- Linux 固定提交构建内嵌程序，web embed 及浏览器沙箱验收通过；镜像
  `sub2api:routing-affinity-b628e0c32`，身份
  `sha256:821eade1ab32b02d9477b52cacad3bb043a32809171146806d3da152d7e0713b`；程序摘要
  `74bb7e73d2d0afd060fcf09d25b89f028c83e8303ab1e9005a91f2e93f86d8c0` 与运行进程一致。
  `0.3.0+r17bj.b628e0c32` 仅为部署标识；没有发布多平台 Release 或正式标签。
- 北京时间 05:52:21 切换应用，05:52:29 验收后恢复公网入口。数据库备份验证、实际连接排空、
  正常退出、鉴权、插件、设置/配置摘要、迁移 checksum 和公网 7 路径/18 个关键资源均通过。
  数据库与 Redis 未重启，无新迁移；只更新镜像绑定，保留 128/32/256 连接配置。
  同时上线此前 `cea6849f00384212a41b3cb45022863f16054c2b` 的智能路由分组展示调整。
- 生产配置没有覆盖首输出时限，采用新默认普通 180/深度思考 600 秒；断线补收上限 180 秒。
  原生 Claude、身份改写、Cookie Pin 0.3.12、质量/救治和计费配置保持。
- 公网 `gpt-6-sol` 流式验收完整返回 `OK`，模型一致；请求
  `60f242b3-c8e1-47d4-9350-3b3cafebbfaf` 仅生成一条用量记录，套餐 #37、倍率 2.5、余额计费。
  账号 #7201 的近期成功、缓存及延迟同步可读。此单次通过不代表所有供应商可用或故障切换实测。
- 未执行生产故障注入、压测、五次重连及 180/600 秒超时实等；未重跑独立数据库集成。
  此前供应商 Cloudflare/失效分组/空白流的原因边界保留，不能因本轮上线宣称供应商已修复。
- 证据：`/opt/sub2api-backups/releases/routing-affinity-20261010-b628e0c32/`；回退目标为
  `sub2api:smart-routing-66a0e5a44`，仅排空后回退应用，保留当前数据及连接配置。
  当前完整快照见[部署状态](deployment-state.md)，后续记录提交不改变运行代码身份。

### 分组标题位置纠正（2026-10-10，已部署）

- 用户指出上一轮把分组标题移到厂商上方不符合要求。现改为厂商卡片在上，下方一行左侧
  “分组”、右侧“智能路由”，再下方显示分组选择；彩色标签和完整下拉详情保持。
- 修正前主分支 `af9bef235828df607e2f1ee1710c1bcebb26e121`；直接提交到 main 的结果为
  `76d211c7260b7b37aac99716c17f19d86c46d4c8`。用户随后明确要求修正完成后上传并部署；
  实际发布结果与验证追加于下方。
  未改变后台路由、计费或数据，未纳入工作区原有 r17bk 研究记录。
- 本次验证：创建/编辑共用的 KeysView 15 项测试通过，新增厂商先于分组开关的顺序断言；
  前端生产构建（含类型检查）及后端 `go test -tags=embed ./internal/web` 通过。
  本地浏览器核验普通/智能模式的顺序和彩色标签；该阶段尚未执行线上验收。
- 用户追加部署授权后，从固定功能提交构建并上线镜像 `sub2api:key-group-layout-76d211c72`，
  身份 `sha256:2d6624f579aea1e47aecee04053547e1a7f2c7977782474d216e116c3bfc907d`；程序 SHA-256
  `356aaa30b3b6aeb4b403870f210c58d204d6d19c7cab427f28330d487c4d4754` 与运行进程一致。
  北京时间 06:17:56 切换、06:18:05 验收恢复接入；持锁备份及校验、实际连接排空、正常停机、
  健康/鉴权/插件/配置/迁移验收通过，Nginx 逐字恢复；数据库、Redis 与原超时配置保持。
- 公网 7 个入口及 18 个前端资源摘要符合固定源码，入口 `/assets/index-OkM1uqu4.js`。
  本次未发送收费模型请求、未登录客户账号执行保存；布局在本地模拟表单核验，线上通过
  同一资源的摘要验收。未创建正式标签或 Release，未合入 r17bk。
- 发布证据 `/opt/sub2api-backups/releases/key-group-layout-20261010-76d211c72/`；回退到
  上一镜像 `sub2api:routing-affinity-b628e0c32`，仅回退应用并保留当前数据与连接配置。

## 渠道状态隐藏客户余额错误（2026-10-18，已推送，未部署）

- 用户要求不在客户可见的渠道状态错误列表展示余额/配额及管理员配置为忽略的类别；管理员仍可在运维错误日志查看原记录。本次将错误隐藏应用到管理员和普通用户的渠道状态详细分析，保留普通用户的计数/明细脱敏。
- 主分支基线 `68e39242903f00678dc847e8c26910b82d331716`；提交 `b78fed0cfc5e0ecc3236431d6e9c5ee396bd485b` 已直接提交至 main 并推送 `origin/main`。无数据库迁移；错误分类规则升至 taxonomy v2，旧分类聚合仍可读取，不执行历史全量回填。
- 前端相关 4 个 Vitest 文件共 26 项、TypeScript 类型检查、生产构建、相关 ESLint 和 `git diff --check` 通过。当前机器无 Go 工具链，未能执行 Go 测试；未部署。

## 模型广场折扣价与 WebSocket 安全修复（2026-11-24）

以已登记的 r17.16 为基线。`01bf5cda` 调整广场折扣价展示，`5c0b8469` 将 Gorilla WebSocket 从 v1.5.3 固定到 Go 漏洞库针对 GO-2026-6278 指定的修复提交 `d67f41855da4`。维护者授权完整测试和专项登记。候选版本、固定源码和 CI 链接以 `.github/deployment-candidates.json` 的登记结果为准。

## 2026-11-29 渠道实时状态与密钥分组选择

本项目本地功能，用户确认修复审查的五项问题后合并并推送 main。主线基线为 `4619b7b01fec32f23e8ea852c03a5591c926e510`，功能提交为 `a6f1c3ab6036f6e56df6fa57d7a1995dd34df24b`。渠道卡片与密钥分组共用状态标签，管理员可按组开启收费补测。故障后复测、自然恢复取消、无结论保留结果、输出预算用尽和轻量状态读取详见渠道监控文档。数据库迁移为 280、283。

隔离工作树验证通过：90 项前端测试、修改文件 ESLint、TypeScript 检查、Vite 生产构建、Go 渠道相关专项，以及隔离 PostgreSQL 的 TestChannelIdleProbePostgres。未调用真实上游，未执行生产部署或压测。

## 2026-11-29 每日签到与充值盲盒

本项目本地功能，用户确认规则后授权审查并推送 main。主线基线为 `d279a6fc8ada472ca8e6f730d3812cdff8ce4164`，功能提交为 `a31d306c75d9a0fa3f3bcb4f0107ed0284e693ed`。采用签到资格、七日及长期奖励、签到月历和每日一次的充值盲盒。审查移除了固定盒号，开盒记录与余额入账在一条数据库语句中完成。

隔离源码验证通过 102 项前端回归、生产构建、盲盒概率分布测试及独立 PostgreSQL 签到和盲盒回归。首次迁移回填期间会短时阻止兑卡和订单写入，生产数据量下的耗时未实测。本次未执行生产部署。

## Rawdata v2 采集兼容候选（2026-11-29）

用户授权核对、构建并隔离验证网关候选，生产切流须另行授权。远端登记及生产镜像核对未找到包含采集修复的现成候选。
取实际生产提交 `c83b2baca355145368314ac031cf2dd9a4cb7880`，只移植
`fff691b3caf4de46bd2a1de733a8201b39b420bd` 与 `4619b7b01fec32f23e8ea852c03a5591c926e510`，
冻结为 `0defb1ac320783f59c13a3bff44c97af42fa0404`。改动覆盖 Rawdata v2、原始请求模型 SHA-256
gRPC 元数据以及归档前的 URL 凭据脱敏。保留 r17.17 的数据库、依赖和运行层。
固定提交未登记到 GitHub 候选目录，未分配新发布序号。

项目快速构建流程生成 `v0.2.23+r17.17.fast.0defb1ac3207`，镜像
`sub2api:fast-0defb1ac320783f59c13a3bff44c97af42fa0404-1795940697751354532`，
镜像 ID `sha256:c8a69b784488467766af7e7c2231deda49755f9c161b6f1b2eb602cb847d5b9f`。
前端构建、镜像的四个后端包回归及采集专项测试通过。候选 327 项迁移与生产账本核对一致。
在独立内部网络中复用生产签名版插件 0.3.2，合成 HTTP 请求在旧网关写入 0 条，在候选写入 1 条有效
JSON，管理页使用的接口对同一 UTC 日期返回 1 条。核实网关记录已脱敏，原始请求模型命中既定筛选。
日包验证将这条合成记录的文件时间放在中午截止点前，真实插件调度生成 621 字节 ZIP，
含 1 条与测试文件一致的记录。两份原签名插件（Cookie Pin 0.3.20、sub-data-save 0.3.2）
共同启用的隔离环境通过协议 3 双向交接和后台单活验证。制品和隔离回执保存在服务器私有准备目录
`/opt/sub2api-control/preparations/rawdata-v2-0defb1ac.JIirR5TD/`。
