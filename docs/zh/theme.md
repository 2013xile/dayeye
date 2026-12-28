---
slug: theme
order: 3
title: 更换主题与配色风格
summary: 集中调整主题颜色，再检查浅色和深色模式下的显示效果。
---

## 选一个喜欢的风格

逛逛 [shadcn.io](https://shadcn.io/) 或 [tweakcn.com](https://tweakcn.com/)，也可以搜索 `shadcn theme <关键词>`。没有合适的参考时，直接描述想要的效果就好。

## 把参考交给 Agent

Dayeye 使用 Tailwind CSS v4 和 shadcn/ui。主题变量集中在 `client/ui/theme.css`，例如 `--primary` 和 `--primary-foreground` 分别控制主按钮的背景色和文字颜色。

```prompt
请参考 <主题链接、CSS 变量或风格描述>，调整 client/ui/theme.css 中的浅色和深色主题变量。保留现有组件，检查按钮文字、键盘焦点和侧边栏选中项的对比度。
```

## 检查两种模式

在「设置」里分别切换到浅色和深色模式。用 Tab 键在表单里移动，看看焦点和错误提示是否清晰。检查完可以切回跟随系统。
