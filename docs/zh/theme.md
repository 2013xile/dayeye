---
slug: theme
order: 3
title: 更换主题与配色风格
summary: 挑一套喜欢的配色，或直接说说想要的感觉。让 Agent 改好，再看看白天和晚上用着是否顺眼。
prompts:
  - title: 试一套蓝色主题
    prompt: |
      请把这组 shadcn 配色用到当前 Dayeye 项目的 client/ui/theme.css。浅色模式用 --primary: #1d4ed8、--primary-foreground: #ffffff，深色模式分别用 #93c5fd 和 #172554。把焦点框和侧栏强调色配好，保留跟随系统的选项。在浏览器里截下两种模式的登录页和首页给我对比。
  - title: 让调度台一眼看得清
    prompt: |
      请把这个 Dayeye 应用改成适合调度员的企业蓝风格。主要操作用蓝色，小圆角，表格行距紧凑，分区之间多留白。夜班用的深色模式要有足够的对比度。用电脑和手机尺寸检查两种模式下的键盘焦点、禁用按钮和报错文字。
---

## 先找个喜欢的样子

Dayeye 用的是 Tailwind CSS v4 和 shadcn/ui。颜色按用途取名，集中放在 `client/ui/theme.css` 里。比如 `--primary` 管主按钮的底色，`--primary-foreground` 管按钮上的字。改一对变量，很多页面就跟着变了。

1. 去 [shadcn.io](https://www.shadcn.io/) 或 [tweakcn](https://tweakcn.com/) 挑主题。也可以在 Google 或 GitHub 搜 `shadcn theme linear`、`shadcn theme warm minimal`、`shadcn theme enterprise blue`。
2. 复制主题网址、CSS 变量或 shadcn 安装命令，直接贴给 Agent，让它把配色融入现有主题，保留项目里的组件。
3. 打开「设置」，切换浅色和深色看看。选「跟随系统」，就能随设备自动切换。

## 不会写 CSS，就说使用场景

订单多，想一屏多看几行，还是前台用平板，需要按钮好点一些？顺便说说偏爱的颜色和圆角大小。比如开咖啡店，可以这样说。

```text
背景用暖白色，保存按钮用松绿色。
输入框之间多留一点空，圆角用 6 像素。
晚班常用深色模式，字要清楚，背景别太亮。
```

> 看看空输入框、表格选中行和报错提示。哪处看不清，就截张图发给 Agent，告诉它当时用的是哪种模式。

变量设置和发布步骤见[配置与部署](/zh/docs/deploy)。
