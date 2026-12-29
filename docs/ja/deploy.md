---
slug: deploy
order: 7
group: guide
title: 設定とデプロイ
summary: 設定とシークレットを分けて管理し、Dayeye Cloud 公開、単一バイナリでのセルフホスト、独立した業務 CLI のビルドを行います。
---

## 設定ファイルと環境変数

- **機密ではないアプリ設定は `config.toml` に書く**：`app_name` や `app_logo` などは Git にコミットしておくと、`eye deploy` でも `eye build` でも自動的にバイナリへ組み込まれます。
- **シークレットや環境ごとの値は Git に入れない**：DB パスワード、SMTP 認証情報、SSO シークレットなどはローカルでは `.env`、Dayeye Cloud では `eye env`、セルフホスト時はサーバー環境変数または `CONFIG` ファイルで渡します。

優先順位は高い順に、プロセス環境変数 > `.env` > ディスク上の設定ファイル > 組み込み `config.toml` です。

## Dayeye Cloud へ公開する

未ログインなら最初に `eye login https://cloud.dayeye.dev` を実行してブラウザーで承認します。あとはプロジェクトフォルダーで実行します：

```sh
eye deploy
```

- 初回は `.dayeye/project.json` をもとに Cloud アプリを自動作成し、紐づけを `.dayeye/cloud.json` に保存します。
- 2 回目以降は同じアプリを更新し、データベースと環境変数はそのまま残ります。既存の Cloud インスタンスへ配備したい場合は `eye deploy --bind <アプリ ID>` を使います。
- 稼働ログは `eye logs -f` でリアルタイム確認できます（`Ctrl+C` で終了）。

Cloud の環境変数やシークレットは `eye env` で管理します（値は画面に表示されず、更新時はアプリが自動で再起動します）：

```sh
eye env set KEY=VALUE
eye env set --from-file .env
eye env list
eye env unset KEY
```

> 安全のため、Dayeye Cloud プレビューでは外部への通信先が許可リストに制限されています。外部 API を呼ぶ場合は Cloud のアプリ設定で許可ドメインを確認してください。

```prompt
<プロジェクト名> の最新の変更を確認してテストを実行し、Cloud 側で設定が必要な環境変数があれば一覧で教えてください。私が確認してから eye deploy で公開してください。
```

## 単一バイナリでセルフホスト

バックエンド・フロントエンド・既定の `config.toml` を 1 つの実行ファイルにまとめられます：

```sh
eye build
./bin/my-app serve
```

Linux VPS や Docker コンテナーに配置し、`ORIGIN` に公開 URL を設定、前段に Caddy や Nginx で HTTPS を付け、`DATA_DIR`（または外部 DB）を定期的にバックアップしてください。サーバー上の別ファイルを使う場合は `CONFIG=/etc/my-app/config.toml` を指定します。

Caddy、Nginx、Cloudflare の背後で動かす場合は、信頼するプロキシの IP または CIDR をカンマ区切りで `TRUSTED_PROXIES` に設定します。同一ホストの例は `127.0.0.1,::1` です。クライアントから届く転送ヘッダーはプロキシで上書きし、直接接続の場合はこの設定を空にしてください。

## 独立した業務 CLI とデバイスログイン

実装した API は自動で `/openapi.json` と CLI に公開されます。`eye build --cli` でフロントエンドや DB ドライバーを含まない軽量なクライアント専用 CLI をビルドし、チームやエージェント環境へ配布できます：

```sh
eye build --cli
./bin/my-app-cli login <アプリの URL>
./bin/my-app-cli --help
```

ログインはブラウザーのデバイスコード承認を使います（エージェントからは非ブロッキングの `login --start --json` を利用可能）。パスワードや Cookie をチャットや端末に貼り付ける必要はありません：

```ui
device-approve
```
