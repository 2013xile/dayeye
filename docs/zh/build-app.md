---
slug: build-app
order: 5
title: 开发页面、功能与数据
summary: 从同事每天要办的一件事开始。先把流程说清，再用两个账号试一遍，看看谁能做什么。
prompts:
  - title: 先理清报修流程，再动手
    prompt: |
      我想在当前 Dayeye 项目里做报修。员工能提交和查看自己的工单，调度员能给所有工单派单、结单。请先列出页面、字段、权限和验收用例，有拿不准的地方问我。等我确认再写代码。用「我的工单」替换 client/pages/home.tsx，加数据库迁移和带类型的接口，在服务端校验权限。跑测试，并在浏览器用两种身份验收。
  - title: 给工单表加优先级筛选
    prompt: |
      检查这个 Dayeye 项目的工单表，如果还没有，先问我。用一条新迁移增加优先级，旧记录默认「普通」，给接口加筛选并保留权限检查。用 https://dayeye.dev/ui 的 https://dayeye.dev/r/data-table.json 展示和筛选优先级。保留原数据，补齐中英文，验证升级、清空筛选和手机显示。
  - title: 把网上的折叠面板用到首页
    prompt: |
      参考 https://ui.shadcn.com/docs/components/accordion 的 Accordion，在当前 Dayeye 首页加一个「怎么提交报修？」折叠说明。先检查依赖，沿用项目的 Base UI 控件和主题变量，文案用 useLocale 和 t 做中英文，不要覆盖全局样式。跑测试，再用浏览器检查键盘操作、手机布局和深浅主题。
---

## 先讲一件每天都在做的事

「小王发现打印机坏了，提交报修。小李负责派单。小王能查进度，但看不到别人的工单。」把这段话发给 Agent，让它先列出需要哪些页面、每张表存什么、谁能看谁能改。先看看有没有漏掉的规则，比如结单后谁能重新打开？

1. 确认方案后，把 `client/pages/home.tsx` 里的示例首页换成「我的工单」。
2. 一次做通一个动作。比如「提交报修」，用数据库迁移建表，后端接口检查权限并保存，前端表单提交后显示工单号。
3. 每改一次都让 Agent 跑测试、打开浏览器检查。用小王的账号提交，刷新后还能看到。再换个普通员工账号，试试能不能打开这张工单。

## 从现成的业务组件开始

[Dayeye UI](https://dayeye.dev/ui) 目前只有少量常用业务组件，还在陆续补充。打开 Data Table，切换桌面、平板、手机预览。点 Agent 复制提示词，或点 CLI 复制安装命令，直接发给 Agent。

```sh
npx shadcn@latest add https://dayeye.dev/r/data-table.json
```

记得告诉它每行要显示什么、谁能点哪些按钮。表格负责展示，查数据和拦住越权操作还得靠后端接口。

## 没找到合适的，就去网上挑

Dayeye 用的是标准的 Tailwind CSS v4 和 shadcn/ui。可以逛逛 [ui.shadcn.com](https://ui.shadcn.com/)、[shadcn.io](https://www.shadcn.io/)、[21st.dev](https://21st.dev/) 和 [Origin UI](https://originui.com/)，也可以直接搜 `shadcn <想要的组件>`，比如 `shadcn accordion`。

把页面网址、安装命令或代码片段贴给 Agent，让它沿用项目里的 Base UI 控件和主题变量，用 `t(...)` 补齐多语言文案。

> 加字段前先想好，老工单这一栏填什么？让 Agent 新增一条迁移，在数据副本上试跑，别改已经执行过的迁移。

变量设置和发布步骤见[配置与部署](/zh/docs/deploy)。
