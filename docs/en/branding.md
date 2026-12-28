---
slug: branding
order: 2
title: App Name & Logo
summary: Set the name and logo on the sign-in screen and sidebar, then update the browser tab.
---

## Set the name and logo

Save your logo as `public/logo.svg`. Edit `config.toml` in the project root and commit both files. Use the path the browser requests, without the `public` prefix.

```toml
app_name = "<app name>"
app_logo = "/logo.svg"
```

Saving `config.toml` restarts the backend under `eye dev`. Both `eye deploy` and `eye build` embed these settings in the executable. Use `APP_NAME` or `APP_LOGO` to override a value at runtime for one environment.

## Match the tab icon

Use `public/favicon.svg` for a simplified icon. Keep its `prefers-color-scheme` rule so it stays visible on light and dark tabs.

```prompt
Set app_name to <app name> in config.toml. Use <logo style or image path> for public/logo.svg and set app_logo = "/logo.svg". Adapt public/favicon.svg for light and dark tabs. Check the title, sign-in screen and sidebar.
```

Rebuild or redeploy to include updated settings and SVG files.
