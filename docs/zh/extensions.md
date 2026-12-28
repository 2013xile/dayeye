---
slug: extensions
order: 7
title: 数据库与更多能力
summary: 默认 SQLite 零配置起步，需要时随时换 PostgreSQL/MySQL，或接入审计、邮件与大模型。
---

## 从 SQLite 切换到 PostgreSQL 或 MySQL

Dayeye 默认使用 SQLite，数据存在本地 `data/app.sqlite` 里，不用装任何数据库服务就能跑起来，对于大多数内部工具和中小团队应用已经完全够用。

如果你后面需要托管数据库、多实例共享或对接公司现有的 PostgreSQL / MySQL，直接让 Agent 切换驱动并通过 `DATABASE_URL` 连接即可：

```prompt
请帮我把当前 Dayeye 应用的数据库配置成支持 <PostgreSQL 或 MySQL>，通过 DATABASE_URL 连接，并给我一份安全的切换和旧数据迁移步骤，在我确认前不要改动现有数据。
```

## 审计日志、邮件与外部大模型 / API

- **审计日志与邮件通知**：可以直接让 Agent 引入官方的 `packages/audit`（记录谁在什么时候改了哪些数据）和 `packages/mail`（发送业务通知邮件）。
- **接入外部 API 或大模型**：把 `OPENAI_API_KEY` 等密钥放在本地 `.env` 里，只在后端调用，不要把密钥贴进对话或暴露到前端代码里。

```prompt
请在当前应用的后端接入 <外部 API 或大模型，以及要实现的功能>，从 <环境变量名> 读取密钥，不要硬编码在代码里。把界面入口和错误提示一起做好，并帮我验证整个流程。
```

## 还缺其他能力？

比如文件上传、角色权限细化、定时任务、审批流或 Webhook，你随时可以让 Agent 直接在你的代码库里开发；也欢迎去 [GitHub Issues](https://github.com/2013xile/dayeye/issues) 提需求，或把通用模块提 PR 贡献给社区。
