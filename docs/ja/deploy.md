---
slug: deploy
order: 7
group: guide
title: 設定とデプロイ
summary: 設定をすっきり整理し、Dayeye Cloud へ 1 コマンド公開、セルフホスト、独立した業務 CLI ビルドまで行えます。
---

## 設定は 2 種類に分ける

- **機密ではないアプリ設定は `config.toml` に書く**：`app_name` や `app_logo` などは Git にコミットしておくと、`eye deploy` でも `eye build` でも自動的にバイナリへ組み込まれ、どの環境でも同じ設定で動きます。
- **シークレットや環境ごとの値は Git に入れない**：DB パスワード、SMTP 認証情報、SSO シークレットなどはローカルでは `.env`、Dayeye Cloud では `eye env`、セルフホスト時はサーバー環境変数または `CONFIG` ファイルで渡します。

優先順位は高い順に、プロセス環境変数 > `.env` > ディスク上の設定ファイル > 組み込み `config.toml` です。

## Dayeye Cloud へ 1 コマンドで公開

未ログインなら最初に `eye login <Cloud URL>` を実行してブラウザーで承認します。あとはプロジェクトフォルダーで 1 コマンドだけです：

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

## 単一バイナリで好きなサーバーへセルフホスト

クラウドへのロックインはありません。1 コマンドでバックエンド・フロントエンド・既定の `config.toml` を 1 つの実行ファイルにまとめられます：

```sh
eye build
./bin/my-app serve
```

Linux VPS や Docker コンテナーに配置し、`ORIGIN` に公開 URL を設定、前段に Caddy や Nginx で HTTPS を付け、`DATA_DIR`（または外部 DB）を定期的にバックアップしてください。サーバー上の別ファイルを使う場合は `CONFIG=/etc/my-app/config.toml` を指定します。

## 人や AI エージェント向けの独立した業務 CLI をビルド

実装した API は自動で `/openapi.json` と CLI に公開されます。サーバー内蔵の `./bin/my-app cli` に加え、`eye build --cli` でフロントエンドや DB ドライバーを含まない軽量なクライアント専用 CLI を別途ビルドし、チームやエージェント環境へ配布できます：

```sh
eye build --cli
./bin/my-app-cli login <アプリの URL>
./bin/my-app-cli --help
```

ログインはブラウザーのデバイスコード承認を使うため、パスワードや Cookie をチャットや端末に貼り付ける必要はありません。
