---
slug: branding
order: 2
title: アプリ名とロゴの変更
summary: ログイン画面とサイドバーの表示名とロゴ、ブラウザーのタブに表示するアイコンを変更します。
---

## 名前とロゴを設定する

ロゴを `public/logo.svg` に置き、プロジェクト直下の `config.toml` を編集して、両方を Git にコミットします。ブラウザーから参照するパスには `public` を付けません。

```toml
app_name = "<アプリ名>"
app_logo = "/logo.svg"
```

`config.toml` を保存すると、`eye dev` がバックエンドを再起動します。`eye deploy` と `eye build` はどちらも設定を実行ファイルに埋め込みます。特定の環境だけで表示を変えるには、環境変数 `APP_NAME` または `APP_LOGO` で実行時に上書きします。

## タブのアイコンを合わせる

`public/favicon.svg` には小さくても見分けやすい図柄を使います。明るいタブでも暗いタブでも見えるように、`prefers-color-scheme` の指定を残します。

```prompt
config.toml の app_name を <アプリ名> に変更してください。<ロゴのイメージまたは画像のパス> をもとに public/logo.svg を作り、app_logo = "/logo.svg" を設定してください。public/favicon.svg をライト・ダーク両方に対応させ、タブ、ログイン画面、サイドバーを確認してください。
```

設定や SVG の変更を配布するには、再ビルドまたは再デプロイします。
