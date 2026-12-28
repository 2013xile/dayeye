---
slug: auth
order: 6
title: 接入登录方式与账号安全
summary: 控制谁能注册、按需接入官方登录与安全模块，或让 Agent 补上团队常用的登录方式。
---

## 注册控制与邮箱验证

应用默认自带初始管理员创建和邮箱密码登录。你可以按团队需要决定是否开放自主注册，或开启邮箱验证：

- `ALLOW_SIGNUP`：控制是否允许新用户自行注册（纯内部工具通常保持关闭，由管理员邀请或创建账号）。
- `REQUIRE_EMAIL_VERIFICATION`：控制用户是否需要先验证邮箱。

## 按需接入官方扩展包

Dayeye 把常用的认证与安全能力做成了按需引入的官方模块，空白项目默认不塞这些负担，需要哪块直接让 Agent 接上就行：

- `packages/sso`：GitHub、Google 以及标准 OIDC 单点登录（如 Auth0、Okta、Keycloak、Authing 等）。
- `packages/mail` + `packages/verify`：通过 SMTP 或 Resend 发邮件，以及有时效的邮箱验证链接和数字验证码。
- `packages/mfa/totp`：基于身份验证器 App 的双重验证（2FA）和备用恢复码。

```prompt
请使用 Dayeye 官方扩展包，为当前应用接入 <例如 Google 登录 / GitHub 登录 / 邮箱验证 / 身份验证器 2FA>，并把注册策略设为 <仅管理员邀请 / 开放注册>。告诉我需要配置哪些环境变量，不要把密钥写进代码。
```

## 需要的登录方式还没内置？

如果你需要飞书（Lark）、企业微信、钉钉、微信扫码、短信验证码或 Passkey，有三种方式都可以走通：

1. **直接让 Agent 在你的项目里实现**：完整源码 100% 归你所有，不受框架限制。
2. **给我们提需求**：欢迎到 [GitHub Issues](https://github.com/2013xile/dayeye/issues) 告诉我们你的使用场景。
3. **让 Agent 整理成模块提 PR 贡献回来**：如果你愿意分享给社区，可以让 Agent 按 `dayeye/packages/` 的结构抽离干净并提交 Pull Request。

```prompt
请参考 <飞书 / 钉钉 / 企业微信 / Passkey 等> 官方文档，在当前 Dayeye 应用里接入这种登录方式。把需要填写的回调地址和环境变量列给我，密钥只保存在环境变量中。如果实现比较通用，请保持模块独立，方便后续整理成 PR 贡献给 Dayeye。
```
