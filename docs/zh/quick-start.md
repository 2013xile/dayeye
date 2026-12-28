---
slug: quick-start
order: 1
title: 快速开始
summary: 在本地创建 Dayeye 应用，或拉取已有的预览应用继续开发。
---

用 Coding Agent 打开一个空目录，把 `<项目名>` 换成你想用的目录名，例如 `my-app`。

```prompt
请对照 Dayeye 的 README 检查 Go、Node.js、pnpm 和 eye CLI，帮我安装缺少的工具。用 eye new 创建 <项目名>，进入项目目录运行 eye dev。确认本地页面能打开后，告诉我在哪里创建首个管理员账号。
```

## 手动准备环境

- 准备 Go 1.27.5、Node.js 22 或 24，以及 pnpm 11 或 12。
- 在 macOS 或 Linux 上，用以下命令安装 `eye`。如果还没有发布包，可按 [源码构建说明](https://github.com/2013xile/dayeye#quick-start) 安装。

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
eye version
```

## 在本地创建应用

```sh
eye new my-app
cd my-app
eye dev
```

1. 打开[本地应用](http://127.0.0.1:5173)，创建首个管理员账号。
2. 登录后按 `?` 打开指南，按 `Esc` 关闭。
3. 按 `Ctrl+C` 停止服务。下次在项目目录运行 `eye dev` 即可。

## 拉取已有的 Dayeye Cloud 预览

已有预览应用时，跳过 `eye new`。从控制台复制网址和应用 ID，替换下面的占位符。登录时在浏览器中确认授权，拉取时使用新目录。

```sh
eye login <cloud-url>
eye pull <app-id> ./my-app
cd my-app
eye dev
```

> 拉取的内容包括初始模板源码和当前 SQLite 数据库快照。可以用原账号登录，请勿将快照提交到 Git。

准备发布改动时，参阅[配置与部署](/zh/docs/deploy)。
