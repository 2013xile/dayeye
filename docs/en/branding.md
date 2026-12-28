---
slug: branding
order: 2
title: App Name & Logo
summary: Put your name on the sign-in page and sidebar, then give the browser tab an icon people can recognize.
prompts:
  - title: Give my project a new identity
    prompt: |
      Rename this Dayeye app to North Pier with APP_NAME. Design a simple monochrome pier for public/assets/logo-v1.svg and point APP_LOGO to /assets/logo-v1.svg. Add an adaptive public/favicon.svg. Rebuild and check the browser title, sign-in screen and expanded and collapsed sidebar in both themes.
  - title: Prepare a Cloud preview for a client
    prompt: |
      Design a leaf for Fern Studio as a single-line SVG with a viewBox and namespace. Show me the design, confirm the linked Cloud app, then use eye env set to update APP_NAME and APP_LOGO together. Check sign-in and the sidebar without redeploying.
---

## Choose a name and logo

Ask your agent to set `APP_NAME` to the name customers will see. For `APP_LOGO`, use a public image URL, a single line of SVG or a path the app already serves. To update a linked Cloud preview with an existing image, run this command.

```sh
eye env set APP_NAME="North Pier" APP_LOGO=/assets/logo-v1.svg
```

> Both values are public. Open the image in a private window to make sure customers can see it before signing in.

## Include new artwork in the build

- Put the logo in `public/assets/logo-v1.svg`. Change the filename when you replace the image so browsers fetch the new version.
- Use `public/favicon.svg` for the tab icon. Check it at 16 pixels on light and dark backgrounds.

Rebuild when files change. For publishing and variable settings, see [Deploy & Env](/docs/deploy).
