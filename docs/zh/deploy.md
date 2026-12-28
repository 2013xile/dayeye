---
slug: deploy
order: 7
group: guide
title: 配置与部署
summary: 分层管好配置与密钥，一键发到 Dayeye Cloud、单二进制自托管，并打包独立业务 CLI 给 Agent 调用。
---

## 两类配置，分开放最省心

- **普通非敏感配置写进 `config.toml`**：比如 `app_name`、`app_logo` 等，直接提交到 Git。`eye deploy` 和 `eye build` 都会把 `config.toml` 自动打进可执行文件里，本地、云端和自托管一次生效。
- **密钥与环境差异放环境变量**：比如数据库密码、SMTP 密钥、SSO Secret，**绝不提交到 Git**。本地开发放在 `.env` 里，云端用 `eye env` 管理，自托管时用服务器环境变量或外部 `CONFIG` 文件传入。

同一项配置的优先级从高到低是：进程环境变量 > `.env` > 磁盘配置文件 > 随程序打包的 `config.toml`。

## 一键发布到 Dayeye Cloud

如果你还没登录过 Cloud，先在终端运行 `eye login <Cloud 地址>` 并在浏览器点一下确认。之后在项目目录里只需一条命令：

```sh
eye deploy
```

- 首次运行时，Eye 会按 `.dayeye/project.json` 自动为你创建一个 Cloud 应用，并把绑定关系记在 `.dayeye/cloud.json`。
- 之后每次运行 `eye deploy` 都会直接更新同一个应用，原有数据库和云端环境变量完整保留。如果想发布到已有的云端实例，用 `eye deploy --bind <应用 ID>`。
- 运行 `eye logs -f` 可以实时查看线上日志（按 `Ctrl+C` 退出）。

管理云端密钥或环境覆盖项，用 `eye env` 即可（不会在终端打印明文值，改完会自动重启生效）：

```sh
eye env set KEY=VALUE
eye env set --from-file .env
eye env list
eye env unset KEY
```

> 为了安全，Dayeye Cloud 预览环境默认限制了对外访问域名，如果应用要调用外部 API，可以在 Cloud 应用设置里查看允许访问的白名单。

```prompt
请帮我检查当前项目 <应用名称> 的改动，跑一遍测试确认没有问题后，告诉我线上需要配置哪些环境变量，等我确认后帮我用 eye deploy 发布到 Dayeye Cloud。
```

## 单二进制自托管，零云端锁定

不想依赖任何托管平台时，一条命令把后端、前端和默认 `config.toml` 编成单个可执行文件：

```sh
eye build
./bin/my-app serve
```

把这个文件放到任意 Linux 服务器或 Docker 容器里即可运行。上线前把 `ORIGIN` 设为你的正式域名、用 Caddy 或 Nginx 配好 HTTPS，再定期备份 `DATA_DIR` 或外部数据库。如果需要在服务器上使用独立的配置文件，可以通过 `CONFIG=/etc/my-app/config.toml` 指定。

## 打包独立业务 CLI，供人或 AI Agent 调用

你在 Dayeye 里写的业务接口会自动生成 OpenAPI 文档（`/openapi.json`）以及配套 CLI。除了服务端自带的 `./bin/my-app cli`，还可以用 `eye build --cli` 单独编出一个轻量的纯客户端 CLI（不包含前端资源与数据库驱动），发给同事或部署到跑 Agent 的机器上：

```sh
eye build --cli
./bin/my-app-cli login <你的应用地址>
./bin/my-app-cli --help
```

登录采用浏览器设备码授权，不需要在终端或对话里粘贴密码或 Cookie。
