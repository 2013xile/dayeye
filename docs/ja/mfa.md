---
slug: mfa
order: 11
group: packages
title: 二要素認証（MFA / TOTP）
summary: packages/mfa/totp で認証アプリのワンタイムコードとバックアップ用リカバリーコードを導入します。
---

## 主な機能

`packages/mfa` とサブパッケージ `packages/mfa/totp` は認証アプリによる二要素認証（2FA）を提供します：

- **ローカル QR コード生成**：Google Authenticator、1Password、Apple パスワードなど標準 TOTP アプリに対応し、外部の QR 生成サービスを使いません。
- **シークレットの暗号化保存**：`mfa.NewAEAD` を使って暗号化保存し、暗号鍵は環境変数で独立管理します。
- **バックアップ用リカバリーコード**：有効化時に 8 個の使い捨てコードを発行し、端末紛失時も復旧できます。

## UI コンポーネントと導入プロンプト

```ui
two-factor-dialog
```

```prompt
この Dayeye アプリの <管理者アカウント / 全ユーザー> に認証アプリ 2FA とバックアップ用リカバリーコードを追加してください。バックエンドには公式の packages/mfa と packages/mfa/totp を組み込み、フロントエンドでは npx shadcn@latest add https://dayeye.dev/r/two-factor-dialog.json を実行して 2FA Setup Dialog をインストール・接続してください。必要な暗号鍵の環境変数名を教えてもらい、登録・ログイン検証・解除までローカルで確認してください。
```

> SMS OTP や Passkey が必要になった場合も、`packages/mfa` をベースにエージェントで拡張したり、[GitHub Issues](https://github.com/2013xile/dayeye/issues) で要望・PR を送ったりできます。
