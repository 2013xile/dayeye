---
slug: theme
order: 3
title: Theme & Visual Style
summary: Change shared colors in one file and check the result in both modes.
---

## Choose a style

Browse [shadcn.io](https://shadcn.io/) or [tweakcn.com](https://tweakcn.com/), search for `shadcn theme <keyword>`, or describe the look you want in your own words.

## Apply it to the project

Dayeye uses Tailwind CSS v4 and shadcn/ui tokens in `client/ui/theme.css`. Paste your reference below. Color pairs such as `--primary` and `--primary-foreground` control a button and its label together.

```prompt
Adapt <theme URL, CSS variables or description> to the existing light and dark tokens in client/ui/theme.css. Keep the components intact and check button labels, focus rings and selected sidebar items for contrast.
```

## Check both modes

In Settings, switch between Light and Dark. Try tabbing through a form and reading an error message in each mode. Choose System to follow your device again.
