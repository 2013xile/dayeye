---
slug: extensions
order: 7
title: 连接数据库与更多能力
summary: 选择数据库，记录操作历史，或接入外部服务。
---

## 使用 SQLite 或切换数据库

默认使用 SQLite，数据保存在 `data/app.sqlite`。切换到 PostgreSQL 或 MySQL 时，需要在 `server/database.go` 中引入对应驱动，重新构建，并在 `.env` 里设置 `DATABASE_URL`。修改连接地址不会搬迁原有数据。

```prompt
请用空的测试库验证切换到 <PostgreSQL 或 MySQL> 的步骤。接入驱动，通过 DATABASE_URL 连接并验证表结构迁移。先给我备份、迁移和核对记录的方案，暂时不要改动原库。
```

## 记录操作和发送邮件

用官方的 `packages/audit` 在同一笔事务中记录谁修改了哪些数据。事务提交成功后，再用 `packages/mail` 发送通知。

## 接入外部 API 或大模型

把 `LLM_API_KEY` 等密钥放在不提交到 Git 的 `.env` 文件中，仅由服务端读取。不要把密钥贴进对话、前端代码或日志。

```prompt
请在服务端为 <业务操作> 接入 <API 或模型>。从 <环境变量名> 读取密钥，只发送必要字段，并设置超时。用模拟响应测试成功、报错和超时三种情况。
```

还缺其他能力时，可以让 Agent 先在本地实现，也可以去 [GitHub Issues](https://github.com/2013xile/dayeye/issues) 提需求，或把可复用的代码和测试整理成独立包，提交 PR。
