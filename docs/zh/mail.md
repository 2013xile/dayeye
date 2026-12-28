---
slug: mail
order: 9
group: packages
title: 邮件发送（Mail）
summary: 用 packages/mail 通过 SMTP、Resend 发送邮件，本地开发还能直接落盘预览。
---

## 三种发信方式，开发和上线平滑切换

`packages/mail` 是 Dayeye 官方的轻量发信模块，支持三种发信后端：

- **本地文件模式**：开发调试时不用先申请邮箱服务，邮件直接写入本地目录方便检查内容和链接。
- **SMTP**：对接企业邮箱、Postmark、Amazon SES、QQ/阿里企业邮等任意标准 SMTP 服务。
- **Resend**：配置一个 API Key 即可发信，适合现代 SaaS 应用。

> 发信账号密码和 API Key 属于敏感密钥，请放在本地 `.env` 或部署环境的环境变量中，不要提交到 Git。

## 让 Agent 帮你接好发信能力

```prompt
请使用 Dayeye 官方的 packages/mail 为当前应用接入邮件发送能力，本地开发先用文件模式方便调试，生产环境支持通过 <SMTP 或 Resend> 发信。把需要配置的环境变量列给我，并在 <触发发信的业务场景，例如新工单通知或邀请同事> 里接上发信逻辑。
```
