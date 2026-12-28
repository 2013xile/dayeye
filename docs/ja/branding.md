---
slug: branding
order: 2
title: アプリ名とロゴの変更
summary: ログイン画面とサイドバーにお店の名前を表示し、ブラウザーのタブにも目印を付けましょう。
prompts:
  - title: アプリのロゴとアイコンを作る
    prompt: |
      APP_NAME でこの Dayeye アプリを「港の台帳」に改名してください。桟橋をかたどった単色 SVG を public/assets/logo-v1.svg に作成し、APP_LOGO に /assets/logo-v1.svg を指定してください。明暗に対応する public/favicon.svg も用意し、再ビルド後に両テーマでタブ、ログイン画面、開閉時のサイドバーを確認してください。
  - title: お客様向けのデモを用意する
    prompt: |
      花屋「若葉」のために名前空間と viewBox を含む 1 行の SVG で葉を描いてください。図案を見せて連携先の Cloud アプリを確認し、eye env set で APP_NAME と APP_LOGO をまとめて更新してください。再デプロイせずにログイン画面とサイドバーを確認してください。
---

## アプリ名と画像を選ぶ

お客様に表示する名前を `APP_NAME` に設定するようエージェントに頼みます。`APP_LOGO` には公開画像の URL、1 行の SVG、配信済みの画像パスが使えます。既存の画像で連携中の Cloud プレビューを更新してみましょう。

```sh
eye env set APP_NAME=港の台帳 APP_LOGO=/assets/logo-v1.svg
```

> どちらの値も公開されます。ログイン前でも画像が見えるか、プライベートウィンドウで確認しましょう。

## 新しい画像をビルドに含める

- ロゴは `public/assets/logo-v1.svg` に保存します。更新時はファイル名を変えると、ブラウザーが新しい画像を取得します。
- タブ用の `public/favicon.svg` は明暗どちらの背景でも 16 ピクセルで見分けられるか確認します。

ファイルを変更したら再ビルドします。公開と変数の設定については[設定とデプロイ](/ja/docs/deploy)をご覧ください。
