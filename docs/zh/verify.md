---
slug: verify
order: 10
group: packages
title: 邮箱验证与验证码（Verify）
summary: 用 packages/verify 生成有时效的一次性验证链接和数字验证码，配合邮件完成账号校验。
---

## 适用场景

`packages/verify` 负责生成和校验带有过期时间的一次性凭证，兼容 SQLite、PostgreSQL 和 MySQL，常见用途包括：

- **新用户邮箱验证**：注册后发送一次性确认链接，点击完成激活（可配合 `REQUIRE_EMAIL_VERIFICATION` 控制未验证账号的访问范围）。
- **数字验证码（OTP）**：用于邮箱登录验证码、修改绑定邮箱或敏感操作二次确认。
- **密码重置链接**：生成短时效、用后即焚的重置令牌，防止重复使用。

通常搭配[邮件发送（Mail）](/zh/docs/mail) 一起使用，并做好发送频率限制，避免被刷接口。

## 让 Agent 帮你接上验证流程

```prompt
请使用 Dayeye 官方的 packages/verify 配合 packages/mail，为当前应用加上 <邮箱验证链接 / 数字验证码登录 / 找回密码> 流程。加上合理的过期时间和重发频率限制，把需要配置的环境变量列给我，并在本地用文件发信模式跑通完整流程。
```
