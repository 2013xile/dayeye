---
slug: sso
order: 8
group: packages
title: シングルサインオン（SSO）
summary: packages/sso で GitHub・Google・標準 OIDC を導入、またはエージェントで独自プロバイダーを追加します。
---

## 標準対応プロバイダー

`packages/sso` は必要なときだけ導入できる公式 SSO パッケージで、3 つの方式を標準サポートしています：

- **GitHub**：開発者向けツールやエンジニアチームに最適。
- **Google**：Google Workspace や通常の Google アカウントに最適。
- **標準 OIDC**：Auth0、Okta、Keycloak、Authing、Microsoft Entra など任意の OpenID Connect サービスに対応。

`ALLOW_SIGNUP` と組み合わせることで、初回 SSO ログイン時の自動アカウント作成を許可するか、招待済みユーザーのみに制限するかを制御できます。

## UI コンポーネントと導入プロンプト

```ui
auth-flow
```

```prompt
この Dayeye アプリに <GitHub / Google / OIDC サービス名> ログインを追加してください。バックエンドには公式の packages/sso を組み込み、フロントエンドでは必要に応じて npx shadcn@latest add https://dayeye.dev/r/auth-flow.json を使ってログイン画面にプロバイダーボタンを追加してください。新規登録は <既存・招待ユーザーのみ / 初回ログイン時に自動作成> にし、コールバック URL と環境変数一覧を教えてください。シークレットはコードに書かないでください。
```

## Feishu・WeCom・DingTalk・Passkey などが必要な場合

まだ組み込まれていないログイン方式が必要な場合も、3 つの方法があります：

1. **エージェントにアプリ内へ直接実装してもらう**：ソースコードは 100% あなたのものなので自由に拡張できます。
2. **要望を出す**：[GitHub Issues](https://github.com/2013xile/dayeye/issues) でユースケースを共有してください。
3. **モジュール化して PR で貢献する**：`packages/sso` の構成に沿って整理し、`dayeye/packages/` へ Pull Request を送れます。

```prompt
<Feishu / WeCom / DingTalk / Passkey> の公式ドキュメントを参照して、この Dayeye アプリにログイン方式を追加してください。コールバック URL と環境変数一覧を教えてもらい、シークレットは環境変数のみで管理し、後から Dayeye へ PR 貢献しやすい独立した構成にしてください。
```
