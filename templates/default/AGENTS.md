# 应用事实

见 README.md 的开发、构建、验证步骤。main.go 负责配置与嵌入，server/ 为 chi 路由和会话，database/migrations 为版本迁移，client/ 为双语 React 界面。浏览器验收在 tests/，Go 测试随包。测试通过临时数据目录 运行。

- 在项目根执行 `pnpm install --frozen-lockfile`，分别运行 `CGO_ENABLED=0 go run .` 和 `pnpm dev`。浏览 http://127.0.0.1:5173 ，Ctrl+C 停止。
- [开发指引](.agents/skills/develop/SKILL.md) · [认证测试](server/auth_test.go) · [启动和验收](README.md)。
- `CGO_ENABLED=0 go test -count=1 ./...`，`pnpm typecheck && pnpm build && pnpm test:e2e`。默认测试使用临时 SQLite。敏感值不入库。

Use Dayeye Core v0.1.0 without workspace replacements. Register typed Huma operations in server/, append migrations, and verify persistent SQL sessions across restarts. Check `go run . openapi` and `go run . cli --help` alongside browser tests. Use the matching pre-release Go proxy described in README.md until the module is published.
