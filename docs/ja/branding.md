---
slug: branding
order: 2
group: guide
title: アプリ名とロゴ
summary: デフォルトの Dayeye 表示を、自分のサービス名・ロゴ・タブアイコンに差し替えます。
---

## エージェントにまとめて変更してもらう

変更したいアプリ名と、使いたい画像のパスまたはロゴのイメージをそのまま伝えてください：

```prompt
この Dayeye アプリの名前を <アプリ名> に変更してください。<ロゴのイメージまたはローカル画像パス> をもとに public/logo.svg と、ライト・ダーク両対応の public/favicon.svg を用意し、config.toml の app_name と app_logo を更新してください。変更後、ログイン画面とサイドバーを両テーマで確認してください。
```

## 設定の仕組み

機密ではないブランド設定は、プロジェクト直下の `config.toml` に書いて Git で管理します：

```toml
app_name = "<アプリ名>"
app_logo = "/logo.svg"
```

- `public/logo.svg` はログイン画面とサイドバーに表示されます（URL には `public` を含めません）。`app_logo` には公開画像 URL や 1 行の SVG も指定できます。
- `public/favicon.svg` はブラウザーのタブアイコンです。ライト・ダーク両方のタブで見やすい配色にしておくと安心です。
- `config.toml` を保存するとローカル開発に自動反映され、ビルド時にも実行ファイルへ組み込まれます。特定の環境だけ上書きしたい場合は、実行時に `APP_NAME` と `APP_LOGO` 環境変数を使えます。
