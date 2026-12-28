---
slug: theme
order: 3
group: guide
title: 主题与配色
summary: 找一套顺眼的 shadcn 主题，或者用大白话描述你想要的感觉，剩下的交给 Agent。
---

## 先去挑一套喜欢的样式

Dayeye 的界面基于 Tailwind CSS v4 和 shadcn/ui，全站配色、圆角和深浅模式都集中在 `client/ui/theme.css` 里。你不需要懂 CSS，直接挑喜欢的参考就行：

- 去 [shadcn.io](https://shadcn.io/) 或 [tweakcn.com](https://tweakcn.com/) 逛一逛，看到喜欢的配色直接复制页面链接、CSS 变量或安装命令。
- 也可以在 Google 或 GitHub 搜索 `shadcn theme + 风格关键词`，比如 `shadcn theme linear`、`shadcn theme warm`、`shadcn theme blue`。
- 不想找链接的话，直接用大白话告诉 Agent 想要的风格也行（比如「清爽的企业蓝主色、小圆角、表格紧凑一点」）。

## 把参考发给 Agent

```prompt
请参考 <贴入主题链接、CSS 变量，或直接描述想要的配色与圆角风格>，调整当前 Dayeye 应用的主题配色。同时照顾好浅色和深色模式的对比度，保持原有组件结构不变，改完后在浏览器里分别看看浅色和深色效果。
```

## 切换深浅模式看一眼

打开应用里的「设置」，在浅色、深色和跟随系统之间切着看看。觉得哪块颜色偏淡或不够顺眼，直接截张图发给 Agent 让它微调就行。
