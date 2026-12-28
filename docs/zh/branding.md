---
slug: branding
order: 2
title: 更换应用名称与 Logo
summary: 修改登录页和侧边栏的名称与 Logo，并为浏览器标签页设置图标。
---

## 设置名称与 Logo

将 Logo 放在 `public/logo.svg`，编辑项目根目录下的 `config.toml`，并将两个文件一起提交到 Git。浏览器访问的路径不含 `public` 前缀。

```toml
app_name = "<应用名称>"
app_logo = "/logo.svg"
```

保存 `config.toml` 后，`eye dev` 会自动重启后端。`eye deploy` 和 `eye build` 都会把这些设置嵌入可执行文件。如果只想在某个环境中更换名称或 Logo，可以用环境变量 `APP_NAME` 或 `APP_LOGO` 在运行时覆盖对应设置。

## 调整标签页图标

把简化后的图标放在 `public/favicon.svg`。保留 `prefers-color-scheme` 规则，让图标在浅色和深色标签页上都清晰可见。

```prompt
请将 config.toml 中的 app_name 改为 <应用名称>，根据 <Logo 风格或图片路径> 制作 public/logo.svg，并设置 app_logo = "/logo.svg"。同步调整 public/favicon.svg，让它适配浅色和深色背景。检查标签页、登录页和侧边栏。
```

修改设置或 SVG 文件后，重新构建或部署即可发布更改。
