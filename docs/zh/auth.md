---
slug: auth
order: 6
title: 接入登录方式与账号安全
summary: 决定谁能注册，再选择登录和身份验证方式。
---

## 控制注册和邮箱验证

模板提供首个管理员设置和密码登录。添加注册功能时，让 Agent 在服务端接入 Dayeye Core 内置的 `auth.Policy`。只设置变量不会自动生成注册页面。

- `ALLOW_SIGNUP` 控制是否允许用户自行注册。
- `REQUIRE_EMAIL_VERIFICATION` 控制执行受保护的操作前是否必须验证邮箱。

## 按需接入官方包

- `packages/sso` 支持 GitHub、Google 和 OpenID Connect（OIDC）。
- `packages/mail` 负责发邮件，`packages/verify` 生成一次性链接和验证码。
- `packages/mfa/totp` 支持身份验证器应用生成的动态口令。

```prompt
请按需使用 Dayeye 官方包接入 <登录或验证方式>，在服务端执行 <注册和邮箱验证规则>。保留管理员登录入口，测试允许和拒绝两种情况。
```

## 接入其他登录方式

需要飞书（Feishu/Lark）、企业微信（WeCom）、钉钉（DingTalk）、短信验证码（SMS OTP）或通行密钥（Passkey）时，可以让 Agent 在自己的仓库里实现，也可以去 [GitHub Issues](https://github.com/2013xile/dayeye/issues) 提需求。想把实现分享给其他项目，可以整理成独立模块，向 `dayeye/packages/` 提交 PR。

```prompt
请参考官方文档，在当前仓库实现 <登录服务或方式>。列出需要配置的键名，密钥只在服务端读取。测试账号绑定、取消登录和重复提交同一凭证的情况。
```
