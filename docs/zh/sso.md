---
slug: sso
order: 8
group: packages
title: 单点登录（SSO）
summary: 用 packages/sso 接入 GitHub、Google 或标准 OIDC，或让 Agent 补上飞书、钉钉等登录方式。
---

## 支持的登录方式

`packages/sso` 是 Dayeye 官方按需引入的单点登录模块，内置三种接入方式：

- **GitHub**：适合开发者工具或开源团队内部应用。
- **Google**：适合使用 Google Workspace 或个人 Gmail 登录。
- **标准 OIDC**：兼容 Auth0、Okta、Keycloak、Authing、Microsoft Entra 等任意标准 OpenID Connect 服务。

同时可配合 `ALLOW_SIGNUP` 控制是否允许新用户通过 SSO 自动创建账号（内部系统可以关闭自主注册，仅允许已有或受邀账号绑定登录）。

## 配套界面与接入提示词

```ui
auth-flow
```

```prompt
请为当前 Dayeye 应用接入 <GitHub / Google / 标准 OIDC 服务名称> 单点登录：后端引入官方 packages/sso，前端按需运行 npx shadcn@latest add https://dayeye.dev/r/auth-flow.json（或复用现有登录页）补齐第三方登录按钮，注册策略设为 <仅允许已有或受邀账号 / 允许首次登录自动注册>。告诉我需要在第三方后台填写的回调地址和要配置的环境变量，不要把密钥写进代码。
```

## 需要飞书、企业微信、钉钉或 Passkey？

如果团队常用的登录方式目前还没有内置，有三种方式都可以走通：

1. **直接让 Agent 在你的项目里实现**：源码 100% 归你所有，不受框架限制。
2. **提需求**：欢迎去 [GitHub Issues](https://github.com/2013xile/dayeye/issues) 告诉我们你想接哪一家。
3. **整理成模块提 PR**：让 Agent 参考 `packages/sso` 的目录约定抽离干净，向 `dayeye/packages/` 提交 Pull Request 分享给大家。

```prompt
请参考 <飞书 / 企业微信 / 钉钉 / Passkey> 的官方文档，在当前 Dayeye 应用里接入这种登录方式。把回调地址和环境变量清单列给我，密钥只保存在环境变量中，尽量保持代码结构独立，方便后续整理成 PR 贡献给 Dayeye。
```
