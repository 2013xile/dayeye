---
slug: mfa
order: 11
group: packages
title: 双重验证（MFA / TOTP）
summary: 用 packages/mfa/totp 为账号加上身份验证器动态口令和备用恢复码。
---

## 给高权限账号多加一层保护

`packages/mfa` 与子包 `packages/mfa/totp` 提供完整的身份验证器双重验证（2FA）能力：

- **本地生成二维码**：支持 Google Authenticator、1Password、Apple 密码等任意标准 TOTP 验证器 App，不依赖外部二维码服务。
- **密钥加密存储**：验证器密钥通过 `mfa.NewAEAD` 加密后落库，加密主密钥独立保存在环境变量中。
- **备用恢复码**：开启 2FA 时一次性生成 8 个备用恢复码，手机丢失或更换时仍能安全找回账号。
- **配套现成界面**：[Dayeye 组件库](/zh/ui) 里已经内置了完整的 `Two-Factor Dialog` 弹窗组件，可以直接复用。

## 让 Agent 为应用开启 2FA

```prompt
请使用 Dayeye 官方的 packages/mfa 与 packages/mfa/totp，为当前应用的 <管理员账号 / 所有用户> 加上身份验证器双重验证（2FA）和备用恢复码。复用项目里的 Two-Factor Dialog 界面，告诉我需要设置的加密密钥环境变量，并在本地走通开启、登录校验和关闭流程。
```

> 如果未来还需要短信验证码或 Passkey，同样可以让 Agent 基于 `packages/mfa` 扩展，或在 [GitHub Issues](https://github.com/2013xile/dayeye/issues) 提需求、提 PR 贡献回来。
