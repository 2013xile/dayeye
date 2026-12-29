---
slug: verify
order: 10
group: packages
title: メール確認と認証コード（Verify）
summary: packages/verify で確認リンクと数字 OTP コードを発行します。
---

## 主な使い道

`packages/verify` は SQLite・PostgreSQL・MySQL に対応した、有効期限付き使い捨てトークン／数字コード管理パッケージです：

- **メール確認リンク**：新規登録時の確認リンク発行と、`REQUIRE_EMAIL_VERIFICATION` による未確認アカウント制御。
- **数字 OTP コード**：メール認証コードログイン、メールアドレス変更確認、重要操作の追加確認。
- **パスワード再設定リンク**：短時間で失効し再利用できない安全なリセットトークン。

通常は[メール送信（Mail）](/ja/docs/mail)と組み合わせて使い、再送レート制限も併せて設定します。

## エージェントに検証フローを頼む

```prompt
Dayeye 公式の packages/verify と packages/mail を使って、このアプリに <メール確認リンク / 数字 OTP ログイン / パスワード再設定> を追加してください。適切な有効期限と再送制限を設け、必要な環境変数を一覧にした上で、ローカルのファイル出力モードで一連の流れを確認してください。
```
