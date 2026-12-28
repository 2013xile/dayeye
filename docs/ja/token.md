---
slug: token
order: 13
group: packages
title: API トークン（Token）
summary: packages/token で CI・スクリプト・外部連携向けの個人／組織 API トークンを発行・管理します。
---

## 個人トークンと組織トークンをすっきり両立

`packages/token` は SQLite・PostgreSQL・MySQL に対応し、単一チームでもマルチテナント SaaS でもそのまま使える構成です：

- **安全な保存**：`de_pat_` や `de_org_` など任意のプレフィックスに対応。平文は作成時に 1 度だけ返し、DB には SHA-256 ハッシュと末尾 4 文字のみ保存します。
- **個人と組織の分離**：`owner_type` / `owner_id` と `created_by` で管理するため、メンバー退職時に個人トークンを一括失効させても、その人が作成した組織トークンは止まりません。
- **スコープと有効期限**：任意の `scopes`、有効期限、負荷を抑えた最終利用日時の記録、即時失効と古いレコードのクリーンアップを備えています。
- **既製 UI ブロック**：[Dayeye UI](/ja/ui) の `API Tokens` コンポーネントで一覧・作成・一度限りのコピー表示・失効確認をそのまま組み込めます。

## エージェントに API トークン管理を組み込んでもらう

```prompt
Dayeye 公式の packages/token を使って、このアプリに <個人 API トークン / 組織 API トークン> の管理機能を追加し、API Tokens UI ブロックを再利用してください。API は Authorization: Bearer で検証し、<必要なスコープまたは所有者の権限> を適用して、作成・コピー・認証リクエスト・失効までローカルで確認してください。
```
