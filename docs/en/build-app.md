---
slug: build-app
order: 5
group: guide
title: Build Pages & UI
summary: Align on the workflow before your Agent writes code, and install ready-made shadcn/ui components.
---

## Agree on the plan before coding

Describe the real workflow in plain language — who uses it, what they record, and who can view or edit what — and ask your Agent to propose the pages, fields, and permissions before writing code:

```prompt
I want to build <describe your workflow in plain words: who uses it, what they track, and who can view or edit what> in this Dayeye app. First propose the pages, data fields, and access rules, and ask me about anything unclear. Wait for my confirmation before writing code.
```

> Build one working end-to-end flow at a time (database table, API, page, and permission checks), verify it in the browser, and then move on to the next feature.

## Reuse business blocks and community components

For searchable, filterable, sortable tables, you can install Dayeye's `Data Table` block directly; browse the full set of blocks (app shell, log viewer, environment editor, and more) in [Dayeye UI](/ui):

```ui
data-table
```

```prompt
Build the full-stack <module, e.g. Orders or Customers> page in this Dayeye app: create the database migration and paginated filter API on the backend, run npx shadcn@latest add https://dayeye.dev/r/data-table.json to install Data Table on the frontend, and wire it to real data matching the current theme and locale.
```

Our own library is still small and growing steadily. Because Dayeye uses standard Tailwind CSS v4 and shadcn/ui, **you are never limited to our blocks** — browse [ui.shadcn.com](https://ui.shadcn.com/), [shadcn.io](https://shadcn.io/), [21st.dev](https://21st.dev/), or [originui.com](https://originui.com/), or search `shadcn <component>` (kanban, calendar, chart, stepper), and hand the link or install command directly to your Agent.
