# 应用事实

见 README.md 的开发、构建、验证步骤。main.go 负责配置与嵌入，server/ 为 chi 路由和会话，database/migrations 为版本迁移，client/ 为双语 React 界面。浏览器验收在 tests/，Go 测试随包。测试通过临时数据目录或 PostgreSQL 隔离 schema 运行。

- 在项目根执行 `pnpm install --frozen-lockfile`，分别运行 `CGO_ENABLED=0 go run .` 和 `pnpm dev`。浏览 http://127.0.0.1:5173 ，Ctrl+C 停止。
- [开发指引](.agents/skills/develop/SKILL.md) · [认证测试](server/auth_test.go) · [启动和验收](README.md)。
- `CGO_ENABLED=0 go test -count=1 ./...`，`pnpm typecheck && pnpm build && pnpm test:e2e`。不设置 TEST_DATABASE_URL 测临时 SQLite，指定测试用 PostgreSQL 连接串复跑。敏感值不入库。

CRM 规则在 [客户测试](server/customers_test.go) 和 [权限测试](server/scope_test.go)，可选参考见 [领域问题](knowledge/crm.md)。使用独立空库并设置 APP_DEMO_MODE=true 体验。server/customers.go 与 client/pages/customers/ 实现工作台。

Use Dayeye Core v0.1.0 without workspace replacements. Register typed Huma operations in server/, append migrations, and verify persistent SQL sessions across restarts. Check `go run . openapi` and `go run . cli --help` alongside browser tests. Use the matching pre-release Go proxy described in README.md until the module is published.
