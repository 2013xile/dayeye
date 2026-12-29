---
slug: build-app
order: 5
group: guide
title: 开发页面与组件
summary: 先把业务流程讲清楚再让 Agent 动手，列表和表单界面可以直接安装现成组件。
---

## 先对齐方案，再写代码

用 Agent 做业务系统时，先用大白话把谁来用、要记录什么、谁能看和改讲清楚，让 Agent 先列页面和字段清单，确认后再写代码：

```prompt
我想在这个 Dayeye 应用里做 <用大白话描述你的业务场景，谁来用、要记录什么、谁能看和改>。请先列出需要哪些页面、数据字段和权限规则，有拿不准的地方先问我，等我确认方案后再开始写代码。
```

> 每次先做通一条完整的核心流程（建表、接口、页面、权限校验），在浏览器里验证后再接着加下一个功能。

## 复用业务组件与社区组件

业务后台最常见的搜索、筛选、排序与分页列表可以直接安装 Dayeye 的 `Data Table` 组件，其他已沉淀组件（如侧边栏壳子、日志查看器、环境变量编辑器）可在 [Dayeye 组件库](/zh/ui) 查看预览和安装命令：

```ui
data-table
```

```prompt
请为 <业务模块，例如订单管理或客户列表> 完成前后端功能：后端建表并实现分页查询与筛选接口，前端运行 npx shadcn@latest add https://dayeye.dev/r/data-table.json 安装 Data Table 组件并接入真实数据，保持和当前主题与多语言一致。
```

目前 Dayeye 自己的组件库还比较小，正在陆续补充。由于底层采用标准的 Tailwind CSS v4 和 shadcn/ui，你也可以从 [ui.shadcn.com](https://ui.shadcn.com/)、[shadcn.io](https://shadcn.io/)、[21st.dev](https://21st.dev/)、[originui.com](https://originui.com/) 或搜索 `shadcn + 组件名`（如看板、日历、图表、步骤条）找到组件，把链接或安装命令直接发给 Agent 接入。
