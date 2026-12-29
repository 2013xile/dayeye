---
slug: token
order: 13
group: packages
title: API トークン（Token）
summary: packages/token で CI・スクリプト・外部連携向けの個人／組織 API トークンを発行・管理します。
---

## 個人トークンと組織トークン

`packages/token` は SQLite・PostgreSQL・MySQL に対応し、単一チームでもマルチテナントアプリでも使える構成です：

- **安全な保存**：`de_pat_` や `de_org_` など任意のプレフィックスに対応。平文は作成時に 1 度だけ返し、DB には SHA-256 ハッシュと末尾 4 文字のみ保存します。
- **個人と組織の分離**：`owner_type` / `owner_id` と `created_by` で管理するため、メンバー退職時に個人トークンを一括失効させても、その人が作成した組織トークンには影響しません。
- **スコープと有効期限**：任意の `scopes`、有効期限、負荷を抑えた最終利用日時の記録、失効と古いレコードのクリーンアップを備えています。

## UI コンポーネントと導入プロンプト

```ui
api-tokens
```

```prompt
この Dayeye アプリに <個人 API トークン / 組織 API トークン> 管理機能を追加してください。バックエンドには公式の packages/token を組み込み、フロントエンドでは npx shadcn@latest add https://dayeye.dev/r/api-tokens.json を実行して API Tokens ブロックをインストール・接続してください。保護ルートで Authorization: Bearer を検証し、<必要なスコープまたは所有者の権限> を適用して、作成・コピー・認証リクエスト・失効までローカルで確認してください。
```
