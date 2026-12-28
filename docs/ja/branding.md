---
slug: branding
order: 2
title: アプリ名とロゴの変更
summary: ログイン画面とサイドバーの表示名とロゴ、ブラウザーのタブに表示するアイコンを変更します。
---

## 名前とロゴを設定する

`public/logo.svg` にロゴを置き、`.env` に次の値を指定します。ブラウザーから参照するパスには `public` を付けません。

```dotenv
APP_NAME="<アプリ名>"
APP_LOGO=/logo.svg
```

`config.toml` を使う場合は `app_name = "<アプリ名>"` と `app_logo = "/logo.svg"` を設定し、起動時に `CONFIG=config.toml` を指定します。

## タブのアイコンを合わせる

`public/favicon.svg` には小さくても見分けやすい図柄を使います。明るいタブでも暗いタブでも見えるように、`prefers-color-scheme` の指定を残します。

```prompt
APP_NAME を <アプリ名> に変更してください。<ロゴのイメージまたは画像のパス> をもとに public/logo.svg を作り、APP_LOGO=/logo.svg を設定してください。public/favicon.svg をライト・ダーク両方に対応させ、再起動後にタブ、ログイン画面、サイドバーを確認してください。
```

設定を変えたら `eye dev` を再起動します。SVG の変更を実行ファイルに反映するには、再ビルドします。
