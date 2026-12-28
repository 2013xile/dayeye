---
slug: build-app
order: 5
group: guide
title: Build Pages & UI
summary: Align on the workflow before your Agent writes code, and reuse ready-made shadcn/ui components.
---

## Agree on the plan before coding

The fastest way to get messy output from a Coding Agent is asking it to build ten pages at once without aligning on rules. Instead, describe the real workflow in plain language and ask your Agent to propose the pages, fields, and permissions first:

```prompt
I want to build <describe your workflow in plain words: who uses it, what they track, and who can view or edit what> in this Dayeye app. First propose the pages, data fields, and access rules, and ask me about anything unclear. Wait for my confirmation before writing code.
```

> Build one working end-to-end flow at a time (database table, API, page, and permission checks), click through it in the browser, and then move on to the next feature.

## Reuse Dayeye blocks — or bring in any shadcn/ui component

[Dayeye UI](https://dayeye.dev/ui) collects real business blocks extracted from our own apps (app shell, data table, log viewer, environment editor, and more). You can preview desktop, tablet, and mobile widths and copy either the Agent prompt or CLI command right from the card.

Our own library is still small and growing steadily. Because Dayeye uses standard Tailwind CSS v4 and shadcn/ui, **you are never limited to our blocks** — browse [ui.shadcn.com](https://ui.shadcn.com/), [shadcn.io](https://shadcn.io/), [21st.dev](https://21st.dev/), or [originui.com](https://originui.com/), or search `shadcn <component>` (kanban, calendar, chart, stepper), and paste the link or command to your Agent:

```prompt
Review <paste component URL or install command> and integrate it into <target page or feature> in this Dayeye app. Match our existing theme, light/dark modes, and translations, wire it to real data, and check both desktop and mobile layouts.
```
