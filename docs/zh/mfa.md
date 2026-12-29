---
slug: mfa
order: 11
group: packages
title: 双重验证（MFA / TOTP）
summary: 用 packages/mfa/totp 为账号加上身份验证器动态口令和备用恢复码。
---

## 功能说明

`packages/mfa` 与子包 `packages/mfa/totp` 提供身份验证器双重验证（2FA）能力：

- **本地生成二维码**：支持 Google Authenticator、1Password、Apple 密码等标准 TOTP 验证器 App，不依赖外部二维码服务。
- **密钥加密存储**：验证器密钥通过 `mfa.NewAEAD` 加密后落库，加密主密钥独立保存在环境变量中。
- **备用恢复码**：开启 2FA 时一次性生成 8 个备用恢复码，手机丢失或更换时仍能恢复账号访问。

## 配套界面与接入提示词

```ui
two-factor-dialog
```

```prompt
请为当前 Dayeye 应用的 <管理员账号 / 所有用户> 接入身份验证器双重验证（2FA）：后端引入官方 packages/mfa 和 packages/mfa/totp，前端运行 npx shadcn@latest add https://dayeye.dev/r/two-factor-dialog.json 安装 2FA Setup Dialog 组件并接通开启、登录校验和关闭流程。告诉我需要设置的加密密钥环境变量，并在本地走通完整流程。
```

> 如果后续需要短信验证码或 Passkey，可以让 Agent 基于 `packages/mfa` 扩展，或在 [GitHub Issues](https://github.com/2013xile/dayeye/issues) 提需求、提 PR 贡献回来。
