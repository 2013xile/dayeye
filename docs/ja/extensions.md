---
slug: extensions
order: 7
title: データベースと拡張機能
summary: まずはゼロ設定の SQLite で始め、必要に応じて PostgreSQL/MySQL や監査ログ・外部 API をつなぎます。
---

## SQLite で始め、必要になったら PostgreSQL や MySQL へ

Dayeye は初期状態で SQLite（`data/app.sqlite`）を使うため、データベースのセットアップ不要ですぐ動きます。多くの社内ツールや中小規模の業務アプリなら、そのまま十分快適です。

マネージド DB や既存の本番データベースにつなぎたくなったら、`DATABASE_URL` で PostgreSQL や MySQL へ切り替えられます：

```prompt
この Dayeye アプリで <PostgreSQL または MySQL> を DATABASE_URL 経由で使えるように構成してください。既存のデータを触る前に、接続確認と移行手順のプランを提示してください。
```

## 監査ログ・メール・外部 API / LLM 連携

- **監査ログと通知**：公式の `packages/audit`（誰がいつ何を変更したか記録）や `packages/mail`（通知メール送信）をエージェントに組み込めます。
- **外部 API や LLM**：`OPENAI_API_KEY` などのキーは `.env` に置き、必ずバックエンド側だけで呼び出します。チャットやフロントエンドにシークレットを入れないでください。

```prompt
この Dayeye アプリのバックエンドに <外部 API や LLM と実現したい処理> を組み込んでください。キーは <環境変数名> から読み取り、ハードコードしないでください。UI とエラー表示も整えて一連の動作を確認してください。
```

## 他にも機能が必要になったら

ファイルアップロード、細かい権限管理、定期バッチ、承認ワークフロー、Webhook なども、そのままエージェントに実装を頼めます。[GitHub Issues](https://github.com/2013xile/dayeye/issues) への要望や、汎用パッケージの PR も歓迎しています。
