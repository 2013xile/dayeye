---
slug: quick-start
order: 1
title: 快速开始
summary: 可以在电脑上从零开始，也可以把云端试用的应用拉到本地。不会敲命令？交给 Agent 就行。
prompts:
  - title: 帮我跑起第一个应用
    prompt: |
      请对照 Dayeye 的 README，检查我的系统以及 Go、Node.js、pnpm 和 eye 的版本。说清楚缺什么，帮我装好。找一个空目录，用 eye new my-app 创建项目，进入项目运行 eye dev，在浏览器里确认能打开。把地址发给我，让我自己创建管理员，再告诉我怎么关停和重新启动。
  - title: 把云端应用拉到本地
    prompt: |
      先问我 Dayeye Cloud 控制台地址和应用 ID。带我在浏览器完成 eye login 授权，用 eye pull 把项目拉到新目录 ./my-app，确保数据库快照不会提交到 Git。启动本地应用，用大白话讲讲首页、接口和数据分别在哪儿。不要改动云端应用。
---

## 先让 Agent 检查电脑

打开 Claude Code、Codex、Cursor 或 OpenCode，选一个空目录，把本章开头的第一条提示词发给它。下面这些工具，哪怕你一个都没装过，也可以让 Agent 帮你检查、安装。

- Go 1.27.5 用来跑后端。
- Node.js 22 或 24、pnpm 11 或 12 用来构建页面。
- `eye` 是 Dayeye 的命令行工具，建项目、启动和发布都靠它。

在 macOS 或 Linux 上，用下面的命令安装 Eye。把第二行也加到终端的启动配置里，下次打开终端就能直接用 `eye`。

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
eye version
```

如果还没有可下载的发行版，让 Agent 按[源码安装说明](https://github.com/2013xile/dayeye#quick-start)准备好环境。接下来两条路，任选一条。

## 在电脑上新建应用

```sh
eye new my-app
cd my-app
eye dev
```

1. 先别关终端，打开[本地应用](http://127.0.0.1:5173)。
2. 填写显示名称、邮箱和密码，创建第一个管理员账号。
3. 登录后按 `?`，或点「指南」，随时回来看这份文档。本地开发和演示模式都能用。

想停下来就回到终端按 `Ctrl+C`。下次进入 `my-app` 目录，再运行 `eye dev` 就行。

## 先在线试用，再接着改

在 [Dayeye Cloud](https://cloud.dayeye.dev) 创建一个空白应用。复制控制台地址和应用 ID，替换下面的两个占位符，尖括号也要一起换掉。登录时按提示到浏览器里确认。

```sh
eye login <cloud-url>
eye pull <app-id> ./my-app
cd my-app
eye dev
```

> 拉下来的是初始模板的完整源码和当前 SQLite 数据库的快照。云端建过管理员，就用原账号登录。快照里有私密数据，别提交到 Git。之后改的代码要自己用 Git 保存，云端部署时上传的是编译好的程序。

在绑定的项目里，Agent 可以用 `eye env list` 查看云端变量名，用 `eye env set APP_NAME=山间仓库` 改名，用 `eye env unset APP_NAME` 恢复默认名称。操作前先看[配置与部署](/zh/docs/deploy)。
