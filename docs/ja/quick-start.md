---
slug: quick-start
order: 1
title: クイックスタート
summary: パソコンで新しく作る方法と、クラウドで試したアプリを手元で編集する方法を紹介します。
prompts:
  - title: 初めてのアプリを起動する
    prompt: |
      Dayeye の README に沿って、私の OS と Go、Node.js、pnpm、eye のバージョンを確認し、足りないツールを説明してインストールを手伝ってください。空の作業場所で eye new my-app を実行し、作成したフォルダーで eye dev を起動してください。ブラウザーで画面を確認し、私が管理者を登録するための URL と停止・再起動の手順を教えてください。
  - title: プレビューを手元に取り込む
    prompt: |
      Dayeye Cloud の管理画面の URL とアプリ ID を私に確認してください。eye login のブラウザー認証を案内し、eye pull で新しい ./my-app に取得してください。データが Git に入らないことを確認してローカルで起動し、ホーム画面、API、データの場所を初心者向けに説明してください。クラウド側は変更しないでください。
---

## 必要なツールをそろえる

Claude Code、Codex、Cursor、OpenCode などで空のフォルダーを開き、ページ冒頭の最初のプロンプトを貼り付けてください。環境の確認も、足りないツールのインストールもエージェントに頼めます。

- Go 1.27.5 でサーバーを動かします。
- Node.js 22 または 24 と pnpm 11 または 12 で画面を作ります。
- `eye` はアプリの作成、起動、公開に使うコマンドです。

macOS と Linux では次の手順で Eye をインストールします。2 行目をシェルの起動設定にも追加しておくと、次回からすぐに使えます。

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
eye version
```

配布版がまだない場合は、[ソースからのセットアップ手順](https://github.com/2013xile/dayeye#quick-start)をエージェントに渡してください。準備ができたら、次のどちらかを選びましょう。

## パソコンで新しく作る

```sh
eye new my-app
cd my-app
eye dev
```

1. ターミナルを開いたまま、[ローカルのアプリ](http://127.0.0.1:5173)にアクセスします。
2. 表示名、メールアドレス、パスワードを入力して、最初の管理者を登録します。
3. ログイン後に `?` キーを押すか、Guide ボタンをクリックします。ローカル開発中やデモ環境では、いつでもこのガイドを開けます。

終了するにはターミナルで `Ctrl+C` を押します。次回は `my-app` で `eye dev` を実行してください。

## クラウドで試してから手元で編集する

[Dayeye Cloud](https://cloud.dayeye.dev) で空のアプリを作ります。以下の山かっこを含む部分を管理画面の URL とアプリ ID に置き換え、ブラウザーでログインを承認します。

```sh
eye login <cloud-url>
eye pull <app-id> ./my-app
cd my-app
eye dev
```

> 初期テンプレートのソース一式と、現在の SQLite データのコピーが届きます。クラウドで管理者を登録済みなら同じアカウントで入れます。データのコピーは非公開にしてください。デプロイで送るのはビルド済みのプログラムなので、編集したソースは Git で管理しましょう。

連携したフォルダーでエージェントに `eye env list` で Cloud の変数名を確認してもらえます。`eye env set APP_NAME=港の台帳` で改名し、`eye env unset APP_NAME` で元に戻せます。変更前に[設定とデプロイ](/ja/docs/deploy)をご覧ください。
