---
name: develop
description: 在当前 Go 与 React 应用内开发、检查业务决定和回归测试。
---

从 AGENTS.md、server/ 的 Go 测试和 tests/e2e.mjs 查阅现行规则。迁移按版本追加，服务端用会话身份限制数据范围。界面沿用本地控件和中英双语。改变规则时记录适用范围和关联测试，区分演示假设与正式决定。用隔离数据库检查成功、拒绝和失败路径，页面修改用真实浏览器回读结果。

Use Dayeye Core v0.1.0 without workspace replacements. Register typed Huma operations in server/, append migrations, and verify persistent SQL sessions across restarts. Check `go run . openapi` and `go run . cli --help` alongside browser tests. Use the matching pre-release Go proxy described in README.md until the module is published.

Append a named migration in database/migrations. Inside Run, get the transaction with `d := db.From(ctx)`. Use `d.Schema().Create(ctx, name, func(t *db.Blueprint) { ... })` or `d.Schema().Alter` for schema changes. Bound every indexed string with `t.String("id").Length(64)`, match foreign key types and collations, and use `?` parameters with d.Exec. Avoid dialect-specific DDL. Run the SQLite tests before and after changing drivers.

## Database drivers

The default build uses only SQLite. In `server/database.go`, add the indicated import and change the return line in `Open` to one of the following.

| Import | Return line |
| --- | --- |
| `"go.laravel.com/db/postgres"` | `return database.Open(url, sqlite.Driver, postgres.Driver)` |
| `"go.laravel.com/db/mysql"` | `return database.Open(url, sqlite.Driver, mysql.Driver)` |

Run `go mod tidy`, rebuild and set `DATABASE_URL` to a `postgres://` or `mysql://` URL. The existing migrations use `d.Schema()` and queries use bound parameters. Neither requires changes. Moving existing data is a separate operation.
