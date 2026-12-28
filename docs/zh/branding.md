---
slug: branding
order: 2
title: 更换应用名称与 Logo
summary: 先让登录页和侧边栏换上自己的招牌，再给浏览器标签页配一个深浅背景都看得清的小图标。
prompts:
  - title: 给应用设计一套标识
    prompt: |
      用 APP_NAME 把这个 Dayeye 应用改名为「山间仓库」。用山峰和屋顶设计极简单色 SVG，保存到 public/assets/logo-v1.svg，把 APP_LOGO 指向 /assets/logo-v1.svg。再做一份适配深浅背景的 public/favicon.svg。重新构建，切换明暗主题，检查标题、登录页和侧边栏展开、收起后的效果。
  - title: 给客户准备云端演示
    prompt: |
      客户的花店叫「青叶花房」。请用带 viewBox 和命名空间的单行 SVG 设计一片叶子。先让我看图，确认绑定的 Cloud 应用，再用一次 eye env set 更新 APP_NAME 和 APP_LOGO。不用重新部署，刷新登录页和侧边栏检查效果。
---

## 选好名称和图片

让 Agent 把 `APP_NAME` 设为客户看到的名称。`APP_LOGO` 可以用公开的图片网址、单行 SVG，或应用已有的图片路径。假设图片已上线，用下面的命令就能更新绑定的 Cloud 预览。

```sh
eye env set APP_NAME=山间仓库 APP_LOGO=/assets/logo-v1.svg
```

> 这两项都会公开显示。用无痕窗口打开图片网址试试，如果还得登录，客户也看不到图。

## 把新图片打包进应用

- 把 Logo 放在 `public/assets/logo-v1.svg`。更新图片时换个文件名，避免浏览器继续用缓存的旧图。
- 浏览器标签页用 `public/favicon.svg`。在深浅背景下都试试，缩到 16 像素也要能认出来。

改动文件后要重新构建。发布和变量设置见[配置与部署](/zh/docs/deploy)。
