---
slug: branding
order: 2
group: guide
title: 应用名称与 Logo
summary: 把默认的 Dayeye 标识换成你自己的产品名字、Logo 和浏览器标签页图标。
---

## 直接交给 Agent 改好

告诉 Agent 你想要的应用名称，再给它一张本地图片路径，或者直接描述你想让它画一个什么样的极简 SVG Logo：

```prompt
请把这个 Dayeye 应用改名为 <应用名称>，按 <Logo 风格描述或本地图片路径> 做好应用 Logo（放到 public/logo.svg）和适配浅色、深色标签页的浏览器图标（public/favicon.svg），更新 config.toml 里的 app_name 和 app_logo。改完后打开登录页和侧边栏，帮我确认浅色和深色主题下的显示效果。
```

## 背后的配置约定

Dayeye 把非敏感的品牌信息放在项目根目录的 `config.toml` 里，和代码一起提交到 Git：

```toml
app_name = "<应用名称>"
app_logo = "/logo.svg"
```

- `public/logo.svg` 用于登录页和侧边栏（访问路径不带 `public` 前缀）；`app_logo` 也可以填公开图片 URL 或单行 SVG。
- `public/favicon.svg` 用于浏览器标签页小图标，建议保留浅色/深色自动适配规则。
- 保存 `config.toml` 后本地开发会自动生效；构建或发布时这些默认配置也会自动打进程序里。如果某个环境需要临时覆盖，可以用 `APP_NAME` 和 `APP_LOGO` 环境变量。
