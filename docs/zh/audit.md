---
slug: audit
order: 12
group: packages
title: 审计日志（Audit）
summary: 用 packages/audit 记录关键业务操作与审计日志。
---

## 记录关键业务操作

业务系统上线后，经常需要追查「这条记录是谁改的」「这个账号是谁删的」。`packages/audit` 是 Dayeye 官方的结构化审计日志包（支持 SQLite、PostgreSQL 和 MySQL）：

- **记录完整上下文**：包含操作人（`actor`）、动作（`action`）、目标对象（`target`）、结果（成功/失败）、请求 ID 和来源 IP。
- **自动脱敏与快照**：附带的 `metadata` 会自动过滤常见敏感字段（如密码、Token），并保留目标名称快照，哪怕原记录被删也能看懂历史。
- **游标分页与定期清理**：内置按时间倒序分页查询和按保留天数清理旧日志的能力。

## 让 Agent 接上审计日志与查看页面

```prompt
请使用 Dayeye 官方的 packages/audit，在当前应用中记录 <需要审计的关键操作，例如修改成员权限、删除订单、导出数据>，并在管理后台增加一个审计日志列表页，支持按动作或操作人筛选和分页查看。
```
