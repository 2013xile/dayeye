---
slug: deploy
order: 7
group: guide
title: 配置与部署
summary: 分层管理配置与密钥，发布到 Dayeye Cloud、单二进制自托管，或打包独立业务 CLI。
---

## 配置文件与环境变量

- **非敏感配置写进 `config.toml`**：例如 `app_name`、`app_logo` 等，直接提交到 Git。`eye deploy` 和 `eye build` 会自动把 `config.toml` 嵌入可执行文件，本地、云端和自托管保持一致。
- **密钥与环境差异放环境变量**：例如数据库密码、SMTP 密钥、SSO Secret，**不要提交到 Git**。本地开发放在 `.env`，云端用 `eye env` 管理，自托管时通过服务器环境变量或外部 `CONFIG` 文件传入。

同一项配置的优先级从高到低为：进程环境变量 > `.env` > 磁盘配置文件 > 随程序打包的 `config.toml`。

## 发布到 Dayeye Cloud

首次使用前运行 `eye login https://cloud.dayeye.dev` 并在浏览器确认授权。之后在项目目录执行：

```sh
eye deploy
```

- 首次运行时，Eye 会按 `.dayeye/project.json` 自动创建 Cloud 应用，并将绑定关系写入 `.dayeye/cloud.json`。
- 后续每次执行 `eye deploy` 都会更新同一个应用，保留原有数据库和云端环境变量。如需部署到已有实例，使用 `eye deploy --bind <应用 ID>`。
- 运行 `eye logs -f` 可实时查看线上日志（按 `Ctrl+C` 退出）。

管理云端密钥或运行时覆盖项使用 `eye env`（不会回显明文值，保存后自动重启生效）：

```sh
eye env set KEY=VALUE
eye env set --from-file .env
eye env list
eye env unset KEY
```

> 出于安全考虑，Dayeye Cloud 预览环境默认限制对外访问域名，如需调用外部 API，可在 Cloud 应用设置中查看出网白名单。

```prompt
请检查当前项目 <应用名称> 的改动，跑一遍测试确认通过后，列出线上需要配置的环境变量名，等我确认后使用 eye deploy 发布到 Dayeye Cloud。
```

## 自托管单二进制

不依赖任何托管平台时，一条命令可将后端、前端和默认 `config.toml` 编译为单个可执行文件：

```sh
eye build
./bin/my-app serve
```

将该文件部署到任意 Linux 服务器或 Docker 容器即可运行。上线前设置正式域名 `ORIGIN`、前置 Caddy 或 Nginx 提供 HTTPS，并定期备份 `DATA_DIR` 或外部数据库。如需使用服务器上的外部配置文件，设置 `CONFIG=/etc/my-app/config.toml`。

使用 Caddy、Nginx 或 Cloudflare 时，将 `TRUSTED_PROXIES` 设为可信代理的 IP 或 CIDR，多个值用逗号分隔。本机代理可用 `127.0.0.1,::1`。配置代理覆盖客户端传入的转发头。直连时留空。

## 独立业务 CLI 与设备码登录

你在 Dayeye 中编写的业务接口会自动生成 OpenAPI 文档（`/openapi.json`）及配套 CLI。使用 `eye build --cli` 可以单独编出不含前端资源和数据库驱动的轻量客户端 CLI，分发给团队成员或安装到运行 AI Agent 的机器上：

```sh
eye build --cli
./bin/my-app-cli login <你的应用地址>
./bin/my-app-cli --help
```

登录采用浏览器设备码授权（Agent 场景可使用 `login --start --json` 非阻塞获取链接与校验码），不需要在终端或对话里粘贴密码或 Cookie：

```ui
device-approve
```
