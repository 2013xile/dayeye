---
slug: extensions
order: 7
title: 连接数据库与更多能力
summary: 刚开始用自带的 SQLite 就行。等业务需要了，再接团队数据库、操作记录或外部服务。
prompts:
  - title: 用数据副本试跑 PostgreSQL
    prompt: |
      给这个 Dayeye 应用保留 SQLite 支持，在 server/database.go 加入 PostgreSQL 驱动，用占位符写出 DATABASE_URL 的配置示例并重新构建。先备份 SQLite，在临时库演练迁移，核对条数并测试登录。列出回退步骤，等我确认再改线上连接。
  - title: 查清谁改了记录
    prompt: |
      请在这个 Dayeye 项目里接入 packages/audit。先问我最想追踪哪项操作，新增迁移，在业务操作的同一事务里记录操作人、动作、对象和时间。加一个只有管理员能看的历史页面，测试越权访问和事务回滚。不要记录密钥或敏感正文。
  - title: 让大模型生成工单摘要
    prompt: |
      给当前 Dayeye 应用加一个后端生成工单摘要的功能。先问我用哪家大模型 API，核对 Cloud 出网白名单。密钥从环境变量 LLM_API_KEY 读取，别传到前端或写进日志。检查用户权限后只发送获准的字段。用虚构工单和模拟接口测试成功、超时和缺少密钥的情况。
---

## 什么时候需要换数据库

SQLite 开箱即用，默认把数据存进 `data/app.sqlite`。刚上手、做 Cloud 预览，或在一台服务器上跑内部工具，都可以先用它。

多人经常同时写入，或者公司有统一的托管数据库，再让 Agent 在自己部署的环境里接入 PostgreSQL 或 MySQL。

1. 先备份旧库，试一次恢复。
2. 让 Agent 加上[对应的驱动](https://github.com/2013xile/dayeye/blob/main/templates/default/.agents/skills/develop/SKILL.md#database-drivers)，重新构建，把 `DATABASE_URL` 指向空的测试库。
3. 单独迁移旧数据，核对条数，试试能否登录，再决定切换时间。

```dotenv
DATABASE_URL=postgres://USER:PASSWORD@HOST:5432/DB_NAME
```

> 只改连接地址，旧数据还在原地。Cloud 预览使用 SQLite，`DATABASE_URL` 是平台保留的变量。

## 谁改了记录，谁该收到通知

- 接入 `packages/audit`，按人、时间、操作和对象记录变更。下次有人问「这单谁改的」，就能查到。
- 用 `packages/mail` 发自动通知。比如工单派给小李，等保存成功再发邮件给他。

## 接外部接口或大模型

请 Agent 在后端读取 `LLM_API_KEY`。把这一项单独写进私密文件，用 `eye env set --from-file ~/.config/my-app.env` 同步到 Cloud。不要把密钥贴进聊天框、发给浏览器或写进日志。

先到 Cloud 的应用设置里看「公网出网白名单」。预览环境只能访问获准的地址，有些环境会完全关闭出网。可以先让 Agent 在本地模拟接口返回的结果。

## 还想加别的功能

文件存储、按角色分配权限（RBAC）、审批流程、定时任务，都可以先让 Agent 在自己的项目里做一个用得上的版本。也欢迎到 [GitHub 提需求](https://github.com/2013xile/dayeye/issues)，或把通用部分整理成包，提交 Pull Request。

变量设置和发布步骤见[配置与部署](/zh/docs/deploy)。
