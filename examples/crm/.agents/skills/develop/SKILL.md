---
name: develop
description: 在当前 Go 与 React 应用内开发、检查业务决定和回归测试。
---

从 AGENTS.md、server/ 的 Go 测试和 tests/e2e.mjs 查阅现行规则。迁移按版本追加，服务端用会话身份限制数据范围。界面沿用本地控件和中英双语。改变规则时记录适用范围和关联测试，区分演示假设与正式决定。用隔离数据库检查成功、拒绝和失败路径，页面修改用真实浏览器回读结果。

Use Dayeye Core v0.1.0 without workspace replacements. Register typed Huma operations in server/, append migrations, and verify persistent SQL sessions across restarts. Check `go run . openapi` and `go run . cli --help` alongside browser tests. Use the matching pre-release Go proxy described in README.md until the module is published.
