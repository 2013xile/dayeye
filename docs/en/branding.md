---
slug: branding
order: 2
group: guide
title: App Name & Logo
summary: Replace the default Dayeye branding with your own product name, logo, and browser tab icon.
---

## Let your Agent update it in one go

Tell your Agent what your app should be called, and either point it to an existing image or describe the minimal SVG logo you want:

```prompt
Rename this Dayeye app to <app-name>. Create or install our logo at public/logo.svg based on <logo style or local image path>, add an adaptive light/dark browser tab icon at public/favicon.svg, and update app_name and app_logo in config.toml. Then open the sign-in screen and sidebar to verify both light and dark modes.
```

## How branding is stored

Non-sensitive branding settings live in `config.toml` at your project root and are committed to Git:

```toml
app_name = "<app-name>"
app_logo = "/logo.svg"
```

- `public/logo.svg` is used on the sign-in screen and sidebar (the URL path omits `public`). `app_logo` can also be a public image URL or a single-line SVG.
- `public/favicon.svg` is used as the browser tab icon; keep light/dark adaptation so it stays crisp on any tab bar.
- Saving `config.toml` applies automatically in local dev, and those defaults are embedded into your builds too. If you ever need an environment-specific override at runtime, `APP_NAME` and `APP_LOGO` take precedence.
