---
slug: build-app
order: 5
title: 开发页面、功能与数据
summary: 先梳理一项业务流程，再为需要的页面选组件。
---

## 先确认需求

说清楚谁来操作、要记录什么，以及哪些人可以查看或修改这些数据。

```prompt
我的需求是 <业务流程和使用者>。请先列出完成这项工作必需的页面、字段和各角色的权限，标明还有哪些问题需要确认。等我确认后再写代码。
```

确认方案后，先做通一个从页面操作到数据保存的完整流程。再换一个没有权限的账号，检查服务端能否拒绝同样的操作。

## 复用合适的组件

[Dayeye 组件库](https://dayeye.dev/ui)目前收录的区块还不多。可以先预览，再复制链接或安装命令。也可以去 [ui.shadcn.com](https://ui.shadcn.com/)、[shadcn.io](https://shadcn.io/)、[21st.dev](https://21st.dev/) 或 [originui.com](https://originui.com/) 挑选 shadcn/ui 组件。

```prompt
请先检查 <组件链接或安装命令>，再把组件用在 <页面和操作> 上。复用项目中的 Base UI 控件、主题和翻译，接入真实数据，测试权限、空状态和手机布局。
```
