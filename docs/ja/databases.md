---
slug: databases
order: 6
group: guide
title: データベース
summary: ゼロ設定の SQLite で始め、必要に応じていつでも PostgreSQL や MySQL へ移行できます。
---

## ゼロ設定の SQLite から始める

Dayeye は初期状態でローカルの SQLite（`data/app.sqlite`）を使います。データベースサーバーの構築は不要で、多くの社内ツールや中小規模の業務アプリならそのまま十分高速かつシンプルに運用できます。

## PostgreSQL や MySQL へ切り替える

マネージド DB や既存の本番データベースにつなぎたくなったら、エージェントにドライバーの追加を頼み、`DATABASE_URL` 経由で接続します：

```prompt
この Dayeye アプリで <PostgreSQL または MySQL> を DATABASE_URL 経由で使えるように構成してください。既存のデータを触る前に、接続確認と移行手順のプランを提示してください。
```

> 切り替えやテーブル変更の前には必ずバックアップを取り、適用済みのマイグレーションを書き換えずに新しいマイグレーションを追加する形で進めてください。
