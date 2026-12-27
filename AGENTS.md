# 在 Dayeye 仓库中工作

本仓库维护 Dayeye 框架的工具、模板、参考应用、独立业务薄库、Skills 与验收测试。**本文件仅面向维护 Dayeye 自身的 Coding Agent；生成给用户项目的 `AGENTS.md` 需独立维护，严禁原样复制本文件。**

## 接手任务流程

1. 检查当前目录、已有代码、Git 状态与局部指引。任务范围以用户指令为准。
2. 先阅读对应项目的 README、AGENTS.md 和相关测试。以实际代码和自动化验收确认现行行为。
3. 先明确一条可观察的验收路径，再做最小完整改动。可用可撤销假设推进时记录假设；涉及业务授权边界、删除真实数据、公开发布等重大决策必须先向用户确认。
4. 在实际模块目录运行测试，同时覆盖成功与失败路径。未实现的命令严禁写成已通过；新增启动或运行方式需同步更新项目 README。

## 工程红线

- **保留用户改动**：绝不回滚或覆盖用户已有修改。
- **后端栈纪律**：使用普通 Go 函数、`chi` 路由与显式依赖传入。数据库首选独立 `go.laravel.com/db`（先验证 `CGO_ENABLED=0` 纯 Go SQLite 与 PG 路径）；若遇兼容阻塞可记录最小重现后回退至 `sqlx + goose`，禁止静默换成 GORM 或引入重型全栈框架。
- **前端栈纪律**：自主实现 Dayeye Admin，允许按需采用 `shadcn/ui` 基础控件与官方默认主题变量；禁止复制第三方 Admin 整套工程、页面或品牌样式。业务差异留在具体业务页。
- **模板完全独立**：生成项目必须可脱离 Dayeye 仓库独立复制并运行，严禁绝对路径依赖、仅在 `go.work` 下生效的 `replace`、以及 `workspace:` 或指向仓库外的前端链接。不为首版提前编写插件接口、通用配置引擎或泛型 CRUD 层。
- **合规与安全**：每个新增依赖记录版本、来源、用途及商用再分发条件。严禁提交凭据、演示数据库、依赖目录或构建产物。未经用户明确要求，禁止安装全局工具、创建远程仓库、发布包或执行线上部署。
- **文档与测试同步**：仓库内 Agent 规则、用户项目指引与业务知识分别维护。变更既有契约时同步更新关联验收，严禁靠删断言让测试通过。

## 完成交接要求

交接时清晰报告：
1. 用户现在可以做什么（含最短启动与停止步骤）；
2. 实际执行过的命令与真实结果；
3. 未验证项及原因；
4. 记录验证环境、工具链和日期。发布 Eye 和导出模板时保留 Apache-2.0 正文与第三方声明。

## 仓库边界

本仓库只维护 Cloud 的客户端接入。Cloud 控制面、Runner、管理端和部署脚本属于独立私有仓库。内部文档在 dayeye-internal 中维护。两边通过 `scripts/build-eye-release.sh` 生成的发行包和 HTTP API 协作。公开项目的构建与测试应能在没有私有仓库的机器上独立完成。

## Commits and documentation

Use English for commit subjects and bodies, README files and code comments. Preserve localized UI text and test fixtures. Check the Git author and committer before committing. Use the contributor's own identity and never substitute a bot account.

Keep the shared packages/mfa package and its packages/mfa/totp subpackage optional. Test packages/mfa, packages/verify and packages/audit independently and include them in the release proxy. Keep all three out of the starter dependency graph.
