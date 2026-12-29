---
slug: token
order: 13
group: packages
title: API 令牌（Token）
summary: 用 packages/token 为 CI、脚本和外部系统签发可吊销的个人或组织 API Token。
---

## 个人与组织令牌

`packages/token` 是 Dayeye 官方的 API 令牌包，兼容 SQLite、PostgreSQL 和 MySQL，单团队应用和多租户系统都适用：

- **安全存储**：支持自定义前缀（如 `de_pat_`、`de_org_`），明文只在创建时返回一次，数据库只保存 SHA-256 哈希和脱敏前后缀。
- **个人与组织隔离**：通过 `owner_type` / `owner_id` 区分个人令牌与组织/项目令牌，并记录 `created_by`；员工离职批量吊销个人令牌时，不会影响组织级令牌。
- **权限范围与生命周期**：支持可选 `scopes`、过期时间、节流更新最近使用时间，以及随时吊销和定期清理旧记录。

## 配套界面与接入提示词

```ui
api-tokens
```

```prompt
请为当前 Dayeye 应用接入 <个人 API Token / 组织级 API Token> 管理能力：后端引入官方 packages/token，前端运行 npx shadcn@latest add https://dayeye.dev/r/api-tokens.json 安装 API Tokens 组件并接通接口。保护路由支持通过 Authorization: Bearer 校验令牌并按需检查 <需要的权限范围或默认继承所属账号权限>，在本地验证创建、一次性复制、带令牌请求和吊销后失效。
```
