---
slug: deploy
order: 8
title: 发布上线与 Agent 调用
summary: 把改好的应用发到云端试用，或放到自己的服务器上。再让另一个 Agent 直接查数据、办业务。
prompts:
  - title: 检查后更新云端预览
    prompt: |
      在当前 Dayeye 项目里先和我核对绑定的 Cloud 应用 ID。停掉本地开发服务，检查待执行的迁移和备份，运行 go test ./...、pnpm typecheck、pnpm build 和浏览器测试。全部通过且我确认目标后，运行 eye deploy，用 eye logs -f 看日志。验证登录和一条旧记录，不要输出私密数据。
  - title: 准备自己部署
    prompt: |
      请先问我的 Linux VPS 用什么架构、域名是什么。用 eye build 把这个 Dayeye 项目打成单个可执行文件，带上许可和声明文件。准备 Docker 和 Caddy 配置，启用 HTTPS，设置 ORIGIN，持久化 DATA_DIR。先在本地测试，写好启停、备份、恢复和回退步骤，暂时别改线上环境。
  - title: 写一份给另一个 Agent 的操作手册
    prompt: |
      读取这个 Dayeye 应用的 /openapi.json 和 ./bin/my-app cli --help，按真实命令写一份简短手册，演示检查服务、查询一条记录和准备一次更新。API_URL、ORIGIN、SESSION 用占位符，别写真实 Cookie。用测试数据验证只读示例，写入前必须让我确认。
---

## 把改动发到 Cloud 预览

按 `Ctrl+C` 停止 `eye dev`。先让 Agent 跑测试、核对绑定的应用、检查数据库改动。如果项目是从 Cloud 拉下来的，进入项目目录执行下面两条命令。

```sh
eye deploy
eye logs -f
```

Eye 会构建并上传新版程序，云端原有的数据库和环境变量都会保留。打开一条熟悉的记录，看看日志有没有报错。按 `Ctrl+C` 就能退出日志查看，应用会继续运行。

> 新程序启动时可能会执行迁移，改动表结构。发布前先备份数据，源码也记得用 Git 保存。

## 放到自己的服务器上

不用绑定云服务，也能把应用放在 Linux VPS、Docker 容器或公司内网服务器上。[Eye](https://github.com/2013xile/dayeye#build-and-deploy) 会把 Go 后端和 React 前端打进同一个可执行文件。本机用 `eye build`，如果服务器是 64 位 Intel 或 AMD 的 Linux 主机，就用下面这条。

```sh
eye build --os linux --arch amd64
```

1. 把 `bin/my-app` 连同许可和声明文件复制到服务器。ARM64 主机要把上面的架构改成 `arm64`。
2. 把 `ORIGIN` 设成用户访问的网址，用 Caddy 或 Nginx 提供 HTTPS。先创建好管理员，再对外开放。
3. 把 `DATA_DIR` 挂载到容器外，定期备份。用了外部数据库也要单独备份，记得试一次恢复。

## 让另一个 Agent 直接查数据

请 Agent 把每个新接口都注册成带类型的 Huma 操作。这样接口会自动出现在 OpenAPI 文档 `/openapi.json` 和应用自带的命令行工具里。其他 Agent 或脚本就能直接调用，省去模拟浏览器点击的步骤。

```sh
./bin/my-app cli --help
./bin/my-app cli system health --json
```

启动服务后先试试健康检查。要连远程应用，配置 `API_URL` 和 `ORIGIN`。需要登录的命令用权限受限的账号，通过环境变量传入 `SESSION`，别把 Cookie 贴进聊天框。先让它查一条，涉及写入时确认后再执行。
