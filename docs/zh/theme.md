---
slug: theme
order: 3
group: guide
title: 主题与配色
summary: 挑一套 shadcn 主题，或直接描述想要的配色与圆角风格，交给 Agent 调整。
---

## 选择主题参考

Dayeye 的界面基于 Tailwind CSS v4 和 shadcn/ui，全站配色、圆角和深浅模式集中在 `client/ui/theme.css` 中。你不需要手写 CSS：

- 前往 [shadcn.io](https://shadcn.io/) 或 [tweakcn.com](https://tweakcn.com/) 浏览主题，复制页面链接、CSS 变量或安装命令。
- 也可以在 Google 或 GitHub 搜索 `shadcn theme + 风格关键词`，例如 `shadcn theme linear`、`shadcn theme warm`、`shadcn theme blue`。
- 或者直接用自然语言描述风格要求（例如「企业蓝主色、小圆角、表格紧凑」）。

## 把参考发给 Agent

```prompt
请参考 <贴入主题链接、CSS 变量，或直接描述想要的配色与圆角风格>，调整当前 Dayeye 应用的主题配色。同时照顾好浅色和深色模式的对比度，保持原有组件结构不变，改完后在浏览器里分别检查浅色和深色效果。
```

## 检查浅色与深色模式

应用内置了外观与语言偏好设置面板（`Preferences Panel`），可以在浅色、深色和跟随系统之间切换。觉得哪处对比度不够理想，直接截图发给 Agent 微调即可。

```ui
preferences
```
