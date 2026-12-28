---
slug: auth
order: 6
title: ログイン方式とセキュリティ
summary: 誰が参加できるかを決めてから、職場のアカウントや認証アプリでログインできるようにしましょう。
prompts:
  - title: 社内アカウントでログインする
    prompt: |
      この Dayeye アプリに packages/sso で Google ログインを追加し、コールバック URL と環境変数名を示してください。初回管理者はパスワードで作成し、発行者と主体識別子でアカウントを紐付けます。登録停止中の新規作成やメールアドレスが重複したときの自動統合を防ぎ、模擬プロバイダーで成功、キャンセル、コールバックの再送をテストしてください。
  - title: メール確認を必須にする
    prompt: |
      この Dayeye アプリの登録と保護対象の操作に Core の auth.Policy を組み込み、packages/mail で SMTP、packages/verify で一度だけ使えるリンクに対応してください。まずローカルで配信を試し、再送制限、未確認時の拒否、期限切れ、再利用をテストしてから REQUIRE_EMAIL_VERIFICATION を有効にしてください。秘密情報は Git やログに残さないでください。
  - title: Lark でログインする
    prompt: |
      公式資料に沿ってこの Dayeye アプリに Lark ログインを追加してください。Dayeye の packages/sso の規約に合わせて共通処理とルートを分け、コールバックと秘密情報の設定手順をまとめてください。認可の拒否とアカウントの競合をテストし、dayeye/packages/ に提案するプルリクエストの下書きを公開せずに見せてください。
---

## 登録できる人を決める

スターターでは最初の管理者を作成し、メールアドレスとパスワードでログインできます。ほかの利用者を迎えるには、登録や招待の流れを作り、[Core のアカウントポリシー](https://github.com/2013xile/dayeye/tree/main/core/auth)を組み込むよう依頼します。アプリ側で判定を行うと、次の設定が有効になります。

メールの配信をテストしたら、連携先の Cloud アプリに両方の設定を反映します。

```sh
eye env set ALLOW_SIGNUP=false REQUIRE_EMAIL_VERIFICATION=true
```

- 誰でも登録できるようにするには `ALLOW_SIGNUP` を `true` にします。招待制なら `false` にして、管理者用の招待機能を用意します。
- メールアドレスの確認後に特定の操作を許可するには、メールが届くことを確かめてから `REQUIRE_EMAIL_VERIFICATION` を有効にします。

## 必要な機能を選ぶ

シングルサインオン（SSO）を使うと、職場のアカウントでログインできます。必要なパッケージを画面とサーバーに組み込んでから、ビルドし直します。

- `packages/sso` は GitHub、Google、標準の OpenID Connect（OIDC）に対応します。Auth0、Okta、Keycloak、Authing などが使えます。
- `packages/mail` は SMTP または Resend でメールを送ります。
- `packages/verify` は有効期限付きの確認リンクや数字のワンタイムコード（OTP）を発行します。
- `packages/mfa/totp` は認証アプリによる二要素認証に対応し、`packages/mfa` と併用して予備の復旧コードを用意できます。

> 管理者でログインした画面を残したまま、プライベートウィンドウで別のアカウントを試しましょう。期限切れのリンクや誤ったコードも試してください。

## 必要なログイン方式がない場合

Feishu / Lark、WeCom、DingTalk、WeChat、SMS 認証、パスキーなどを使いたいときは、次の方法があります。

1. ソースはすべて手元にあるので、自分のアプリに直接追加するようエージェントに頼みます。
2. [GitHub Issues](https://github.com/2013xile/dayeye/issues) で利用場面をお知らせください。
3. 共有する場合は `packages/` の規約に沿って実装とテストをまとめてもらい、確認してからプルリクエストを送ります。

変数の設定場所と公開手順は[設定とデプロイ](/ja/docs/deploy)をご覧ください。
