---
slug: branding
order: 2
title: 更换应用名称与 Logo
summary: 修改登录页和侧边栏的名称与 Logo，并为浏览器标签页设置图标。
---

## 设置名称与 Logo

将 Logo 放在 `public/logo.svg`，在 `.env` 中填写以下两项。浏览器访问的路径不含 `public` 前缀。

```dotenv
APP_NAME="<应用名称>"
APP_LOGO=/logo.svg
```

如果使用 `config.toml`，填写 `app_name = "<应用名称>"` 和 `app_logo = "/logo.svg"`，启动时指定 `CONFIG=config.toml`。

## 调整标签页图标

把简化后的图标放在 `public/favicon.svg`。保留 `prefers-color-scheme` 规则，让图标在浅色和深色标签页上都清晰可见。

```prompt
请把 APP_NAME 改为 <应用名称>，根据 <Logo 风格或图片路径> 制作 public/logo.svg，设置 APP_LOGO=/logo.svg。同步调整 public/favicon.svg，让它适配浅色和深色背景。重启后检查标签页、登录页和侧边栏。
```

修改配置后重启 `eye dev`。要让可执行文件包含新图标，需要重新构建。
