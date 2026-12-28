---
slug: branding
order: 2
title: App Name & Logo
summary: Put your name on the sign-in page and sidebar, then give the browser tab an icon people can recognize.
prompts:
  - title: Give my project a new identity
    prompt: |
      Rename this Dayeye app to North Pier. Design a minimal monochrome SVG pier for public/assets/logo-v1.svg and an adaptive public/favicon.svg for light and dark tabs. Set app_name and app_logo in config.toml, show how to load it with CONFIG, and check the browser title, sign-in page and expanded and collapsed sidebar in both themes.
  - title: Prepare a Cloud preview for a client
    prompt: |
      Prepare two lines for Dayeye Cloud's bulk environment import for a florist called Fern Studio. Use APP_NAME and a compact single-line inline SVG leaf as APP_LOGO. Include a viewBox and an SVG namespace. Show me the preview and explain how to check it on the sign-in page and sidebar without deploying.
---

## Change a running preview

1. Open your app in [Dayeye Cloud](https://cloud.dayeye.dev) and choose Environment Variables.
2. Set `APP_NAME` to the name customers should see and `APP_LOGO` to a public image URL or a single line of `<svg>...</svg>`. You can paste both lines below into bulk import.
3. Save. Cloud restarts the running container automatically. Refresh the page to see the result. No redeploy is needed.

```dotenv
APP_NAME=North Pier
APP_LOGO=<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10" fill="teal"/></svg>
```

> Both values are public. Open an image URL in a private window first. If it asks you to sign in, your customers won't see the logo either.

## Keep the design in Git

Ask your agent to create or replace these two files before building.

- `public/assets/logo-v1.svg` appears beside the app name when you point the logo setting at it.
- `public/favicon.svg` is the tab icon. Keep its light and dark versions readable at 16 pixels.

For self-hosting, save the following in `config.toml` and start the server with `CONFIG=config.toml` in its environment. For local use, you can set `APP_NAME` and `APP_LOGO` in `.env` instead.

```toml
app_name = "North Pier"
app_logo = "/assets/logo-v1.svg"
```

Rebuild with `eye build` or run `eye deploy` for a linked preview. Cloud receives the binary, so set the name and logo path there too. Environment variables take precedence over the file.
