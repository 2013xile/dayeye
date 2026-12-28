---
slug: build-app
order: 5
title: Build Pages & Features
summary: Turn one everyday task into a working page. Start with who does what, then try the result with two accounts.
prompts:
  - title: Plan a ticket desk before coding
    prompt: |
      Plan a support desk in this Dayeye project. Staff can file and view their own tickets. Dispatchers can assign and close any ticket. Propose pages, fields, permissions and tests, and ask about open decisions. Wait for my approval before coding. Then replace client/pages/home.tsx with my queue, add a migration and typed API, enforce access on the server and verify both roles in tests and a browser.
  - title: Add a priority filter to the ticket table
    prompt: |
      In this Dayeye app, inspect the ticket schema first. If it is missing, ask me before continuing. Add priority with a new migration, default existing rows to Normal, and expose a permission-aware API filter. Adapt https://dayeye.dev/r/data-table.json from https://dayeye.dev/ui to show and filter priority. Keep existing records and translations. Test upgrades, clearing the filter and mobile layout.
  - title: Bring in a shadcn accordion
    prompt: |
      Use the Accordion at https://ui.shadcn.com/docs/components/accordion to add a “How do I file a ticket?” panel to this Dayeye home page. Check its dependencies first, adapt it to our Base UI controls, reuse theme tokens and translate with useLocale and t. Keep existing styles. Run tests and check keyboard navigation, mobile and both themes in a browser.
---

## Tell the story before asking for code

“Sam reports a broken printer. Lee assigns the repair. Sam sees the status but cannot read other people's tickets.” Give your agent a story like that. Ask for a list of pages, database fields and who can view or change each record. Review it before coding. Can Sam reopen a ticket?

1. Replace the starter Home in `client/pages/home.tsx` with a useful first screen, such as My tickets.
2. Build one action all the way through. For “submit ticket”, add a database migration to store the fields, a backend API to check access and save them, and a form that shows the result.
3. After each change, run tests and check the browser. Submit as Sam, reload, then try to open the same record as another employee.

## Start with a Dayeye block

[Dayeye UI](https://dayeye.dev/ui) has a small, growing set of core business blocks. Open Data Table and compare desktop, tablet and mobile. Copy the instruction from Agent or the command from CLI and paste it into your agent chat.

```sh
npx shadcn@latest add https://dayeye.dev/r/data-table.json
```

Tell the agent what the rows mean and which actions each person can take. The block supplies the interface. Your API supplies the data and enforces permissions.

## Find more components online

Dayeye uses standard Tailwind CSS v4 and shadcn/ui. Browse [ui.shadcn.com](https://ui.shadcn.com/), [shadcn.io](https://www.shadcn.io/), [21st.dev](https://21st.dev/) or [Origin UI](https://originui.com/). Search for `shadcn <what you want>`, for example `shadcn accordion`.

Paste a page URL, install command or snippet directly into your agent chat. Ask it to adapt the component to the project's Base UI controls, theme tokens and translations with `t(...)`.

> When you add a field, decide what old records should show. Ask for a new migration and test it on a copy of your data. Leave migrations that already ran alone.

See [Deploy & Env](/docs/deploy) for where to set variables and how to publish changes.
