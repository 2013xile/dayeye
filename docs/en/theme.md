---
slug: theme
order: 3
title: Theme & Visual Style
summary: Try a new color scheme on the sign-in screen and a busy table. You can leave the CSS to your agent.
prompts:
  - title: Try a blue theme
    prompt: |
      Apply these shadcn colors to client/ui/theme.css in this Dayeye app. Use --primary: #1d4ed8 and --primary-foreground: #ffffff in light mode, #93c5fd and #172554 respectively in dark mode. Match focus rings and sidebar accents. Keep the system setting and show browser screenshots of sign-in and Home in both modes.
  - title: Make an operations dashboard easier to scan
    prompt: |
      Restyle this Dayeye app for a dispatch team. Use enterprise blue for primary actions, slightly rounded corners, compact rows and generous space between sections. Keep dark mode high contrast. Check keyboard focus, disabled buttons and error messages in both themes on desktop and mobile.
---

## Pick a look you like

Dayeye uses Tailwind CSS v4 and shadcn/ui. In `client/ui/theme.css`, named colors called tokens describe a job. For example, `--primary` colors a main action and `--primary-foreground` colors its label. Changing that pair can update buttons throughout the app.

1. Browse [shadcn.io](https://www.shadcn.io/) or [tweakcn](https://tweakcn.com/). On Google or GitHub, try `shadcn theme linear`, `shadcn theme warm minimal` or `shadcn theme enterprise blue`.
2. Copy the theme URL, CSS variables or shadcn install command into your agent chat. Ask it to adapt the colors to the existing file and preserve your components.
3. Switch between light and dark in Settings. Choose System to follow your device automatically.

## Describe it in your own words

You can also tell your agent where people will use the app. A desk full of orders calls for compact rows. A tablet at a counter needs room to tap. Mention the accent color and how rounded the corners should be.

```text
Use a warm white background and a forest green Save button.
Give each field a little breathing room and round corners by 6px.
Make the dark version comfortable for the night shift.
```

> Check an empty field, a selected row and an error message. If one disappears against the background, send your agent a screenshot and name the theme.

See [Deploy & Env](/docs/deploy) for where to set variables and how to publish changes.
