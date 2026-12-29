---
slug: quick-start
order: 1
group: guide
title: 快速开始
summary: 只需要一个 Coding Agent，几分钟就能把你的第一个 Dayeye 应用跑起来。
---

## 让 Agent 帮你准备环境并启动

打开 Claude Code、Codex、Cursor 或 OpenCode，新建一个空文件夹，把下面这段话发给它（把 `<项目名>` 换成你想用的英文名，比如 `my-app`）：

```prompt
请先阅读 https://dayeye.dev/llm.txt，检查我电脑上是否已经安装 Go、Node.js、pnpm 和 eye CLI，缺什么就帮我装好。然后用 eye new 创建 <项目名>，进入项目目录启动 eye dev，确认本地页面能正常打开后，告诉我访问地址和第一步怎么建管理员账号。
```

## 如果你想自己手动运行

手动运行前先准备好这几项工具：

- Go、Node.js 和 pnpm
- `eye` CLI（在 macOS / Linux 下用下面第一行命令安装）

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
eye new my-app
cd my-app
eye dev
```

1. 打开浏览器访问 [http://127.0.0.1:5173](http://127.0.0.1:5173)，填写昵称、邮箱和密码，创建第一个管理员账号。
2. 登录后，点击左下角侧边栏中「设置」上方的**帮助文档**，即可在新标签页中查看最新的在线文档。
3. 回到终端按 `Ctrl+C` 停止服务；下次在项目目录运行 `eye dev` 即可重新启动。

> 如果当前还没有对应系统的 `eye` 预编译包，可以让 Agent 按 [GitHub 源码说明](https://github.com/2013xile/dayeye#quick-start) 直接帮你编好。

## 从 Dayeye Cloud 在线预览继续开发

如果你先在 Dayeye Cloud 里体验了空白应用，可以直接把它拉到自己电脑上，交给 Agent 继续写业务。复制控制台里的应用 ID，替换下面的占位符：

```sh
eye login https://cloud.dayeye.dev
eye pull <应用 ID> ./my-app
cd my-app
eye dev
```

执行 `eye login` 时会给出一条授权链接和校验码，在浏览器里点一下确认即可。

> `eye pull` 会把初始模板源码和云端当前的 SQLite 数据快照一起拉下来，直接用原来的管理员账号登录即可。快照包含本地数据，请不要提交到 Git。

开发完成后准备上线时，继续阅读[配置与部署](/zh/docs/deploy)。
