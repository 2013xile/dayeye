---
slug: deploy
order: 8
title: 設定とデプロイ
summary: 環境変数を設定し、Cloud や自分のサーバーに公開して、エージェントから操作できるようにします。
prompts:
  - title: Cloud の設定を更新する
    prompt: |
      この Dayeye プロジェクトの連携先を確認し、eye env list を実行して、どの項目を変更するか私に聞いてください。変更する変数名を先に見せ、秘密情報は私が用意した非公開ファイルから内容を表示せずに読み込んでください。承認した変更を一度の eye env set で反映し、変数名と更新日時を確認してください。
  - title: 確認してからプレビューを更新する
    prompt: |
      この Dayeye プロジェクトと連携している Cloud のアプリ ID を私に確認してください。開発サーバーを止め、マイグレーションとバックアップを確認して、go test ./...、pnpm typecheck、pnpm build、ブラウザーテストを実行してください。すべて成功し私が対象を確認したら、eye deploy で反映し eye logs -f で確認してください。個人情報を出力せずにログインと既存レコードを確認してください。
  - title: 自分のサーバーに載せる準備をする
    prompt: |
      私の Linux VPS の CPU とドメインを確認し、eye build でこの Dayeye アプリを単一の実行ファイルにまとめ、ライセンスと通知文書を添えてください。Docker と Caddy の設定を用意し、HTTPS、ORIGIN、DATA_DIR の永続化に対応してください。本番は変更せず、ローカルでテストして起動、停止、バックアップ、復元、切り戻しの手順を書いてください。
  - title: 別のエージェント用に手順を書く
    prompt: |
      この Dayeye アプリの /openapi.json と ./bin/my-app cli --help を調べ、稼働確認、レコード検索、更新案の作成に使う実際のコマンドを短い手順書にまとめてください。API_URL、ORIGIN、SESSION は仮の値とし、実際の Cookie は含めないでください。参照例だけをテストデータで検証し、書き込み前には私の確認を求めてください。
---

## 環境変数の設定場所

環境ごとに同じ変数名を使い、値はそれぞれ別に管理します。

- ローカル開発ではプロジェクト直下の `.env` に 1 行ずつ `KEY=VALUE` を書き、`eye dev` を再起動します。
- Cloud では `eye login` と `eye pull` の後、プロジェクト内で自分でもエージェントでも直接 `eye env` を実行できます。`eye deploy --new` または `--bind` で連携した場合も同様です。
- 自分のサーバーでは環境変数を設定するか、`CONFIG=config.toml` で設定ファイルを読み込みます。ファイル内には `app_name` のように小文字で書きます。サーバーの環境変数、`.env`、設定ファイルの順に優先されます。

次の例では Cloud にアプリ名と既存の画像パスを設定し、変数名と更新日時を確認してから、画像の指定を解除して標準のロゴに戻します。

```sh
eye env set APP_NAME="North Pier" APP_LOGO=/assets/logo-v1.svg
eye env list
eye env unset APP_LOGO
```

一括設定では稼働中のアプリが 1 回だけ再起動し、削除では 1 件ごとに再起動します。秘密情報は `eye env set --from-file ~/.config/my-app.env` で取り込むか、`--from-file -` で標準入力から読み込みます。チャット、Git、シェル履歴に値を残さないでください。

## Cloud のプレビューを更新する

`Ctrl+C` で `eye dev` を停止します。エージェントにテストの実行、連携先とデータベースの変更点の確認を頼みましょう。Cloud から取得したプロジェクトのフォルダーで次のコマンドを実行します。

```sh
eye deploy
eye logs -f
```

Eye が新しいプログラムをビルドして送信します。Cloud のデータベースと環境変数はそのまま残ります。見覚えのあるレコードを開き、ログを確認しましょう。`Ctrl+C` でログの表示を終了できます。

> 新しいプログラムの起動時にマイグレーションでテーブルが変わることがあります。事前にバックアップを取り、ソースも Git で管理しましょう。

## 自分のサーバーで運用する

Cloud の契約がなくても Linux VPS、Docker コンテナ、社内サーバーで動かせます。[Eye](https://github.com/2013xile/dayeye#build-and-deploy) は Go のバックエンドと React の画面を一つの実行ファイルにまとめます。手元で使うなら `eye build`、64 ビットの Intel または AMD の Linux サーバー向けなら次のコマンドです。

```sh
eye build --os linux --arch amd64
```

1. `bin/my-app` とライセンス、通知文書をサーバーにコピーします。ARM64 の場合はビルド時に `arm64` を指定します。
2. `ORIGIN` に公開 URL を設定し、Caddy または Nginx で HTTPS を提供します。公開前に管理者を登録します。
3. `DATA_DIR` をコンテナの外に保存し、外部データベースも含めてバックアップと復元を試します。

## エージェントから操作する

新しい API はすべて型付きの Huma 操作として登録するよう依頼しましょう。OpenAPI の `/openapi.json` とアプリの CLI に自動で反映されます。別のエージェントやスクリプトがブラウザーを操作せずに直接呼び出せます。

```sh
./bin/my-app cli --help
./bin/my-app cli system health --json
```

サーバーを起動して稼働確認を試します。リモートの場合は `API_URL` と `ORIGIN` を設定します。認証が必要な操作には権限を絞ったアカウントを用意し、環境変数 `SESSION` で値を渡します。Cookie はチャットに貼らず、まずは参照から始め、書き込む前に内容を確認しましょう。
