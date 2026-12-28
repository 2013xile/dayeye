---
slug: deploy
order: 8
title: 配置与部署
summary: 分别管理各环境的配置，发布预览或自行部署，再让外部 Agent 调用应用。
---

## 哪些配置应该提交到 Git？

- 应用的通用设置写在 `config.toml` 中。将 `app_name`、`app_logo` 等非敏感配置提交到 Git。`eye deploy` 和 `eye build` 都会把这个文件嵌入可执行文件。
- 密钥和各环境的专用配置不要提交到 Git。本地用未跟踪的 `.env`，Dayeye Cloud 用 `eye env`，自行部署时用服务器环境变量或通过 `CONFIG` 指定私有配置文件。

在 `.env` 里每行写一项 `KEY=VALUE`，修改后重启 `eye dev`。同一项配置的优先级从高到低依次为进程环境变量、`.env`、磁盘配置文件、内嵌默认值。

## 发布到 Dayeye Cloud

首次使用时运行 `eye login <Cloud 地址>` 登录。发布前停止 `eye dev` 并运行测试，迁移数据库前先备份。

```prompt
请检查 <项目名称> 的部署目标，说明这次会更新哪个应用，还是会新建应用。运行测试，检查待执行的数据库迁移，列出所需的环境变量名，不要显示值。等我确认后再部署。
```

在项目根目录运行一条命令即可发布。

```sh
eye deploy
```

首次部署时，Eye 根据 `.dayeye/project.json` 中的模板自动创建应用，并将关联信息写入 `.dayeye/cloud.json`。再次部署或在通过 `eye pull` 关联的项目中部署时，Eye 会更新原应用，保留数据库和环境变量。若要将未关联的项目部署到已有应用，请使用 `eye deploy --bind <应用 ID>`。运行 `eye logs -f` 查看实时日志，按 `Ctrl+C` 停止。

## 管理 Cloud 环境变量

在已关联的项目中，从私有文件导入密钥，避免将密钥写入命令历史。文件中只放当前应用需要的变量，排除 `DATABASE_URL` 等保留项。

```sh
eye env set --from-file ~/.config/my-app.env
eye env list
eye env unset APP_NAME
```

列表只显示变量名和更新时间。修改变量会重启运行中的预览。删除覆盖项后，应用会恢复默认值。调用外部 API 前，检查预览是否允许出站访问，以及目标地址是否在允许列表中。

## 部署到自己的服务器

为目标系统和 CPU 架构构建可执行文件。前端和通用设置都已包含在内。

```sh
eye build
./bin/my-app serve
```

启动时，工作目录下的 `config.toml` 会覆盖内嵌的默认值。也可以导出环境变量 `CONFIG=/etc/my-app/settings.toml` 来指定其他文件，该文件必须存在且可读。将 `ORIGIN` 设为对外网址，用 Caddy 提供 HTTPS，定期备份 `DATA_DIR`。使用 Docker 时，将该目录挂载到容器外。

## 让外部 AI Agent 调用应用

将运行中应用的 `/openapi.json` 地址交给 Agent 查看接口定义，也可以让它使用应用内置的 CLI。远程调用时设置 `API_URL` 和 `ORIGIN`。

```sh
./bin/my-app cli --help
./bin/my-app cli system health --json
```

> 先尝试只读操作。需要登录时，通过环境变量传入低权限账号的 `SESSION`，写入前先确认。
