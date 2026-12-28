---
slug: databases
order: 6
group: guide
title: 数据库
summary: 默认 SQLite 零配置起步，需要时随时切换到 PostgreSQL 或 MySQL。
---

## 默认用 SQLite 零配置起步

Dayeye 默认使用 SQLite，数据保存在本地 `data/app.sqlite` 里。不用安装任何数据库服务就能启动，对于大多数内部工具、管理后台和中小团队应用来说，速度够快、备份就是一个文件，完全够用。

## 切换到 PostgreSQL 或 MySQL

当你准备对接托管数据库、多实例共享或公司现有的 PostgreSQL / MySQL 时，让 Agent 接入对应驱动，再通过 `DATABASE_URL` 连接即可：

```prompt
请帮我把当前 Dayeye 应用的数据库配置成支持 <PostgreSQL 或 MySQL>，通过 DATABASE_URL 连接，并给我一份安全的切换和旧数据迁移步骤，在我确认前不要改动现有数据。
```

> 切换数据库或新增字段前，先备份当前数据；让 Agent 通过新增数据库迁移（migration）来演进表结构，不要直接改已经执行过的旧迁移。
