---
slug: auth
order: 6
title: 接入登录方式与账号安全
summary: 先决定谁能进来，再接上同事每天用的账号。需要时，还能加邮箱验证或动态口令。
prompts:
  - title: 接入公司账号
    prompt: |
      请用 packages/sso 给当前 Dayeye 应用加 Google 登录。列出回调地址和环境变量名，首个管理员仍用密码创建。按签发方和用户标识绑定身份，关闭注册时不创建新账号，遇到邮箱冲突先拒绝合并。用模拟服务测试成功、取消和重复回调。
  - title: 验证邮箱再开放功能
    prompt: |
      在这个 Dayeye 项目里把 Core 的 auth.Policy 接入注册和受保护的操作。用 packages/mail 对接 SMTP，用 packages/verify 生成一次性验证链接。先在本地模拟收信，限制重发频率，验证未激活、链接过期和重复点击都能正确处理，再启用 REQUIRE_EMAIL_VERIFICATION。密钥别进 Git 和日志。
  - title: 加上飞书登录
    prompt: |
      请按飞书官方文档给当前 Dayeye 应用加飞书登录。参照 Dayeye 的 packages/sso 约定，把可复用的逻辑和应用路由分开。写清回调地址和密钥配置步骤，测试拒绝授权和账号冲突。整理一份可以贡献到 dayeye/packages/ 的 PR 草稿，先给我看，不要发布。
---

## 先定好谁能注册

初始应用可以创建第一个管理员，用邮箱和密码登录。要让同事加入，先请 Agent 做好注册或邀请流程，接入 [Core 自带的账号策略](https://github.com/2013xile/dayeye/tree/main/core/auth)。应用检查这些开关后，下面的设置才会生效。

测试邮件送达后，在绑定的 Cloud 应用里一次设置两项。

```sh
eye env set ALLOW_SIGNUP=false REQUIRE_EMAIL_VERIFICATION=true
```

- 想开放注册，把 `ALLOW_SIGNUP` 设为 `true`。内部工具只允许受邀加入，就保持 `false`，再给管理员做个邀请入口。
- 想让用户先验证邮箱再使用指定功能，先试试能不能收到邮件，再开启 `REQUIRE_EMAIL_VERIFICATION`。

## 按需接入现成的包

单点登录（SSO）就是让同事直接用已有的工作账号登录。挑需要的包，让 Agent 接好页面和后端，再重新构建。

- `packages/sso` 支持 GitHub、Google 和标准 OpenID Connect（OIDC），比如 Auth0、Okta、Keycloak、Authing。
- `packages/mail` 通过 SMTP 或 Resend 发邮件。
- `packages/verify` 生成有时效的邮箱验证链接和一次性数字验证码（OTP）。
- `packages/mfa/totp` 支持用身份验证器 App 做双重验证，配合 `packages/mfa` 提供备用恢复码。

> 测试时先保留一个已登录的管理员窗口。开无痕窗口用另一个账号试，顺手测一下过期链接和错误验证码。

## 想用的登录方式还没有？

飞书（Lark）、企业微信、钉钉、微信、短信验证码、通行密钥（Passkey）都可以这样办。

1. 全部源码都在你手里，直接让 Agent 在自己的应用里接入。
2. 去 [GitHub Issues](https://github.com/2013xile/dayeye/issues) 说说团队的使用场景。
3. 想分享给大家，就让 Agent 按 `packages/` 的约定整理代码、补好测试，检查后提交 Pull Request。

变量设置和发布步骤见[配置与部署](/zh/docs/deploy)。
