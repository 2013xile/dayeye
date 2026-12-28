---
slug: build-app
order: 5
title: Build Pages & Features
summary: Plan one workflow, then choose components for the pages it needs.
---

## Agree on the scope

Describe who does the work, what they record and who can see or change it.

```prompt
I need <workflow and users>. Before writing code, propose the smallest set of pages, fields and permissions for each role. List open questions and wait for my approval.
```

After review, start with one action from the screen through to the database. Check that the server rejects the same action from a user without permission.

## Reuse a component

The [Dayeye gallery](https://dayeye.dev/ui) is still small. Preview a block and copy its link or install command. You can also pick a shadcn/ui component from [ui.shadcn.com](https://ui.shadcn.com/), [shadcn.io](https://shadcn.io/), [21st.dev](https://21st.dev/) or [originui.com](https://originui.com/).

```prompt
Review <component URL or install command> and adapt it for <page and action>. Reuse the project’s Base UI controls, theme and translations. Connect the real data and test permissions, empty states and mobile layout.
```
