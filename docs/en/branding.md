---
slug: branding
order: 2
title: App Name & Logo
summary: Set the name and logo on the sign-in screen and sidebar, then update the browser tab.
---

## Set the name and logo

Put your logo in `public/logo.svg` and set these values in `.env`. Use the path the browser requests, without the `public` prefix.

```dotenv
APP_NAME="<app name>"
APP_LOGO=/logo.svg
```

If you use `config.toml`, set `app_name = "<app name>"` and `app_logo = "/logo.svg"`. Start the app with `CONFIG=config.toml`.

## Match the tab icon

Use `public/favicon.svg` for a simplified icon. Keep its `prefers-color-scheme` rule so it stays visible on light and dark tabs.

```prompt
Set APP_NAME to <app name>. Use <logo style or image path> for public/logo.svg and set APP_LOGO=/logo.svg. Adapt public/favicon.svg for light and dark tabs. Restart and check the title, sign-in screen and sidebar.
```

Restart `eye dev` after changing settings. Rebuild the executable to include updated SVG files.
