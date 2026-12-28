---
slug: branding
order: 2
title: 更换应用名称与 Logo
summary: 先让登录页和侧边栏换上自己的招牌，再给浏览器标签页配一个深浅背景都看得清的小图标。
prompts:
  - title: 给应用设计一套标识
    prompt: |
      把这个 Dayeye 应用改名为「山间仓库」。用山峰和屋顶设计极简单色 SVG，保存到 public/assets/logo-v1.svg，再做一份能适配深浅背景的 public/favicon.svg。在 config.toml 配好 app_name 和 app_logo，告诉我怎么用 CONFIG 加载。在浏览器里切换明暗主题，检查标题、登录页和侧边栏展开、收起后的效果。
  - title: 给客户准备云端演示
    prompt: |
      客户的花店叫「青叶花房」。请生成能直接粘贴到 Dayeye Cloud 环境变量批量导入框的两行内容，APP_NAME 用店名，APP_LOGO 用单行的叶片 SVG，带上 viewBox 和命名空间。先让我看图，再教我怎么在不重新部署的情况下检查登录页和侧边栏。
---

## 云端改名，保存就生效

1. 在 [Dayeye Cloud](https://cloud.dayeye.dev) 打开应用，进入「环境变量与密钥」。
2. 把 `APP_NAME` 设为应用名称，`APP_LOGO` 填公开可访问的图片网址，或一整行 `<svg>...</svg>`。想先看看效果，可以批量导入下面两行。
3. 保存后，Cloud 会自动重启正在运行的容器。刷新页面就能看到变化，不用重新部署。

```dotenv
APP_NAME=山间仓库
APP_LOGO=<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M1 21 12 3 23 21Z" fill="teal"/></svg>
```

> 这两项都会公开显示。用无痕窗口打开图片网址试试，如果还得登录，客户也看不到图。

## 把品牌文件放进 Git

要长期使用或自己部署，让 Agent 新建或替换两个文件。

- `public/assets/logo-v1.svg` 是登录页和侧边栏用的图，记得把配置指向它。
- `public/favicon.svg` 是浏览器标签页的小图标，要能随系统切换深浅配色，缩到 16 像素也能认出来。

自己部署时，把下面的内容写进 `config.toml`，启动服务前设置环境变量 `CONFIG=config.toml`。本地也可以直接在 `.env` 里写 `APP_NAME` 和 `APP_LOGO`。

```toml
app_name = "山间仓库"
app_logo = "/assets/logo-v1.svg"
```

改完图片用 `eye build` 重新构建。已绑定云端的项目可以用 `eye deploy` 发布。云端收到的是编译好的程序，名称和图片路径也要在云端设置。环境变量的优先级高于配置文件。
