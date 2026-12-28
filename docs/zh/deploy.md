---
slug: deploy
order: 8
title: 配置与部署
summary: 分别管理各环境的配置，发布预览或自行部署，再让外部 Agent 调用应用。
---

## 配置与环境变量

不同环境可使用相同的键名，值各自独立。进程环境变量优先于 `.env`，`.env` 优先于配置文件。

- 本地开发时，在项目根目录的 `.env` 里每行写一项 `KEY=VALUE`，修改后重启 `eye dev`。也可以用 `CONFIG=config.toml eye dev` 加载配置文件。
- Dayeye Cloud 的预览变量保存在对应应用中。运行 `eye login` 登录后，你或 Agent 都可以在已关联的项目目录直接执行下面的命令。
- 自行部署时，设置服务器环境变量，或用 `CONFIG=config.toml` 加载配置文件。TOML 里使用 `app_name` 这样的小写键名。

```sh
eye env list
eye env set KEY=VALUE OTHER_KEY=OTHER_VALUE
eye env unset KEY
```

列表只显示键名和更新时间。每次变更都会重启运行中的预览。批量导入可用 `eye env set --from-file .env`，请先逐项检查，移除仅限本地使用的密钥和 `DATABASE_URL` 等保留项。调用外部 API 前，检查预览是否允许出站访问，以及目标地址是否在允许列表中。

## 发布到 Dayeye Cloud

停止 `eye dev`，涉及数据库迁移时先备份。对于通过 `eye pull` 关联的项目，先让 Agent 检查发布目标。

```prompt
请核对当前项目关联的应用 ID 是否为 <应用 ID>，运行测试并检查待执行的数据库迁移。列出需要调整的配置项，不要显示密钥值。等我确认后再部署。
```

```sh
eye deploy
eye logs -f
```

部署会更新程序，保留预览的数据库和环境变量。按 `Ctrl+C` 停止查看日志。

## 部署到自己的服务器

用 `eye build` 为目标系统和 CPU 架构构建单个可执行文件，里面已包含前端。可以直接运行，也可以放进 Docker。将 `ORIGIN` 设为对外网址，用 Caddy 提供 HTTPS。把 `DATA_DIR` 挂载到容器外并定期备份。

```sh
CONFIG=config.toml ./bin/my-app serve
```

## 让外部 AI Agent 调用应用

将运行中应用的 `/openapi.json` 地址交给 Agent 查看接口定义，也可以让它使用应用内置的 CLI。远程调用时设置 `API_URL` 和 `ORIGIN`。

```sh
./bin/my-app cli --help
./bin/my-app cli system health --json
```

> 先尝试只读操作。需要登录时，通过环境变量传入低权限账号的 `SESSION`，写入前先确认。
