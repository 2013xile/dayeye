---
slug: branding
order: 2
title: アプリ名とロゴの変更
summary: ログイン画面とサイドバーにお店の名前を表示し、ブラウザーのタブにも目印を付けましょう。
prompts:
  - title: アプリのロゴとアイコンを作る
    prompt: |
      この Dayeye アプリを「港の台帳」に改名してください。桟橋をかたどったシンプルな単色 SVG を public/assets/logo-v1.svg に、明暗に対応するタブ用アイコンを public/favicon.svg に作ってください。config.toml の app_name と app_logo を設定し、CONFIG で読み込む手順を示してください。両テーマでブラウザーのタイトル、ログイン画面、開閉時のサイドバーを確認してください。
  - title: お客様向けのデモを用意する
    prompt: |
      花屋「若葉」のデモ用に、Dayeye Cloud の環境変数の一括入力欄に貼れる 2 行を作ってください。APP_NAME は店名、APP_LOGO は名前空間と viewBox を含む 1 行の葉の SVG にしてください。図案を見せてから、再デプロイせずにログイン画面とサイドバーで確認する手順を教えてください。
---

## プレビューですぐに試す

1. [Dayeye Cloud](https://cloud.dayeye.dev) でアプリを開き、Environment Variables を選びます。
2. `APP_NAME` に表示名を、`APP_LOGO` に公開画像の URL か 1 行の `<svg>...</svg>` を入れます。一括入力欄で次の例を試せます。
3. 保存すると、稼働中のコンテナが自動で再起動します。再デプロイは不要です。ページを再読み込みしてみましょう。

```dotenv
APP_NAME=港の台帳
APP_LOGO=<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10" fill="teal"/></svg>
```

> どちらの値も公開されます。画像の URL はプライベートウィンドウで開いてみてください。ログインを求められる画像は、お客様にも表示されません。

## Git に保存して使い続ける

次のファイルを作成または差し替えるようエージェントに依頼します。

- `public/assets/logo-v1.svg` はログイン画面とサイドバー用です。設定で画像のパスを指定します。
- `public/favicon.svg` はタブ用です。明暗に合わせて色が変わり、16 ピクセルでも見分けられる形にしましょう。

自分のサーバーでは次の内容を `config.toml` に保存し、環境変数 `CONFIG=config.toml` を指定して起動します。手元では `.env` に `APP_NAME` と `APP_LOGO` を設定する方法もあります。

```toml
app_name = "港の台帳"
app_logo = "/assets/logo-v1.svg"
```

画像を変更したら `eye build` で作り直します。連携済みのプレビューには `eye deploy` で反映します。クラウドに届くのは実行ファイルなので、名前と画像のパスはクラウド側でも設定してください。環境変数が設定ファイルより優先されます。
