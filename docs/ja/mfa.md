---
slug: mfa
order: 11
group: packages
title: 二要素認証（MFA / TOTP）
summary: packages/mfa/totp で認証アプリのワンタイムコードとバックアップ用リカバリーコードを導入します。
---

## 重要なアカウントをもう一段守る

`packages/mfa` とサブパッケージ `packages/mfa/totp` で、認証アプリによる二要素認証（2FA）をすぐ組み込めます：

- **ローカル QR コード生成**：Google Authenticator、1Password、Apple パスワードなど標準 TOTP アプリに対応し、外部の QR 生成サービスを使いません。
- **シークレットの暗号化保存**：`mfa.NewAEAD` を使って暗号化保存し、暗号鍵は環境変数で独立管理します。
- **バックアップ用リカバリーコード**：有効化時に 8 個の使い捨てコードを発行し、端末紛失時も安全に復旧できます。
- **既製 UI ブロック**：[Dayeye UI](/ja/ui) の `Two-Factor Dialog` をそのまま再利用できます。

## エージェントに 2FA の組み込みを頼む

```prompt
Dayeye 公式の packages/mfa と packages/mfa/totp を使って、このアプリの <管理者アカウント / 全ユーザー> に認証アプリ 2FA とバックアップ用リカバリーコードを追加してください。Two-Factor Dialog ブロックを再利用し、必要な暗号鍵の環境変数名を教えてもらい、登録・ログイン検証・解除までローカルで確認してください。
```

> SMS OTP や Passkey が必要になった場合も、`packages/mfa` をベースにエージェントで拡張したり、[GitHub Issues](https://github.com/2013xile/dayeye/issues) で要望・PR を送ったりできます。
