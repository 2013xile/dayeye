---
slug: token
order: 13
group: packages
title: API 令牌（Token）
summary: 用 packages/token 为 CI、脚本和外部系统签发可吊销的个人或组织 API Token。
---

## 和设备码登录有什么区别？

- **设备码登录（`cli login`）**：适合人和交互式 AI Agent 在终端里通过浏览器授权登录，不用粘贴长期密钥。
- **API 令牌（`packages/token`）**：适合无人值守的 CI 流水线、Webhook、定时脚本或外部系统调用。

## 支持个人 Token 与组织 Token

`packages/token` 兼容 SQLite、PostgreSQL 和 MySQL，采用多态归属设计，单团队和多租户系统都适用：

- **安全存储**：支持自定义前缀（如 `de_pat_`、`de_org_`），创建时仅展示一次明文，数据库只存 SHA-256 哈希和脱敏前后缀。
- **个人与组织分离**：通过 `owner_type` / `owner_id` 区分个人令牌与组织/项目令牌，并记录 `created_by`；员工离职批量吊销个人令牌时，不会误伤公司级的组织令牌。
- **权限范围与生命周期**：支持可选 `scopes`、过期时间、节流更新最近使用时间，以及随时软吊销和定期清理。
- **配套现成界面**：[Dayeye 组件库](/zh/ui) 提供 `API Tokens` 管理组件，包含列表、新建弹窗、一次性明文复制提示和吊销确认。

## 让 Agent 帮你接上 API 令牌管理

```prompt
请使用 Dayeye 官方的 packages/token，为当前应用加上 <个人 API Token / 组织级 API Token> 管理能力，复用 API Tokens 界面组件。接口请求支持通过 Authorization: Bearer 校验令牌，并按需检查 <需要的权限范围或默认继承所属账号权限>。在本地验证创建、一次性复制、调用接口和吊销后失效。
```
