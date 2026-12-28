---
slug: deploy
order: 8
title: 設定とデプロイ
summary: 環境ごとに設定を管理し、プレビューや自分のサーバーに公開して外部エージェントと連携します。
---

## 設定と環境変数

キー名は共通でも、値は環境ごとに設定します。プロセスの環境変数、`.env`、設定ファイルの順に優先されます。

- ローカルではプロジェクト直下の `.env` に `KEY=VALUE` を一行ずつ書き、`eye dev` を再起動します。`CONFIG=config.toml eye dev` でファイルも読み込めます。
- Dayeye Cloud ではプレビューごとに変数を保存します。`eye login` の後、連携済みのプロジェクトで次のコマンドを実行します。エージェントにも依頼できます。
- 自分のサーバーでは環境変数を設定するか、`CONFIG=config.toml` で設定ファイルを読み込みます。TOML では `app_name` のように小文字のキーを使います。

```sh
eye env list
eye env set KEY=VALUE OTHER_KEY=OTHER_VALUE
eye env unset KEY
```

一覧にはキー名と更新日時が表示されます。変更のたびに稼働中のプレビューが再起動します。一括設定には `eye env set --from-file .env` を使えます。事前にローカル専用の秘密情報と `DATABASE_URL` などの予約キーを除いてください。外部 API を使うときは、外部通信が有効で接続先が許可リストにあるか確認します。

## Dayeye Cloud に公開する

`eye dev` を停止し、マイグレーションの前にバックアップを取ります。`eye pull` で連携したプロジェクトで公開先を確認します。

```prompt
連携先が <アプリ ID> と一致するか確認し、テストを実行して未適用のマイグレーションを調べてください。値を表示せず、変更が必要な設定項目を挙げてください。私が承認するまでデプロイは待ってください。
```

```sh
eye deploy
eye logs -f
```

プログラムが更新され、プレビューのデータベースと環境変数は引き継がれます。`Ctrl+C` でログの追跡を終了します。

## 自分のサーバーで運用する

対象の OS と CPU に合わせて `eye build` を実行すると、フロントエンドを含む実行ファイルが一つできます。直接起動するか Docker で実行し、`ORIGIN` に公開 URL を設定して Caddy で HTTPS を提供します。`DATA_DIR` はコンテナの外に永続化し、定期的にバックアップします。

```sh
CONFIG=config.toml ./bin/my-app serve
```

## 外部の AI エージェントから呼び出す

稼働中のアプリの `/openapi.json` を渡すと、エージェントが API の定義を確認できます。アプリ内蔵の CLI も利用できます。リモート接続には `API_URL` と `ORIGIN` を設定します。

```sh
./bin/my-app cli --help
./bin/my-app cli system health --json
```

> まずは読み取りから試します。認証が必要なら権限を絞ったアカウントの `SESSION` を環境変数で渡し、書き込み前に内容を確認します。
