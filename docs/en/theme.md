---
slug: theme
order: 3
group: guide
title: Theme & Visual Style
summary: Pick a shadcn theme — or describe the look in plain words — and let your Agent apply it.
---

## Pick a theme reference

Dayeye is styled with Tailwind CSS v4 and shadcn/ui, with semantic color tokens in `client/ui/theme.css`. You don't need to write CSS yourself:

- Browse [shadcn.io](https://shadcn.io/) or [tweakcn.com](https://tweakcn.com/) and copy the page URL, CSS variables, or install command for a theme you like.
- Or search Google / GitHub for `shadcn theme` plus a keyword, such as `shadcn theme linear`, `shadcn theme warm`, or `shadcn theme blue`.
- Or describe the vibe in plain words (for example, "crisp blue accent, subtle rounded corners, compact tables").

## Hand it to your Agent

```prompt
Update this Dayeye app's theme using <paste theme URL, CSS variables, or a plain-language style description>. Make sure both light and dark modes have clean contrast, keep the existing components intact, and check both modes in the browser when done.
```

## Check light and dark modes

The starter includes a built-in `Preferences Panel` for switching between Light, Dark, and System. If anything looks too faint or off-balance, take a screenshot and ask your Agent to adjust it.

```ui
preferences
```
