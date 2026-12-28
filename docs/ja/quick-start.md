---
slug: quick-start
order: 1
title: クイックスタート
summary: Dayeye アプリを手元で作成するか、既存のプレビューを取り込んで開発を続けます。
---

コーディングエージェントで空のフォルダーを開き、`<プロジェクト名>` を `my-app` などのフォルダー名に置き換えます。

```prompt
Dayeye の README に沿って Go、Node.js、pnpm、eye CLI を確認し、足りないツールのインストールを手伝ってください。eye new で <プロジェクト名> を作成し、その中で eye dev を実行してください。画面が開くことを確認し、最初の管理者を登録する場所を教えてください。
```

## 手動で環境を整える

- Go 1.27.5、Node.js 22 または 24、pnpm 11 または 12 を用意します。
- macOS と Linux では次のコマンドで `eye` をインストールできます。リリース前は[ソースからのビルド手順](https://github.com/2013xile/dayeye#quick-start)を参照してください。

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
eye version
```

## 新しいアプリを起動する

```sh
eye new my-app
cd my-app
eye dev
```

1. [ローカルのアプリ](http://127.0.0.1:5173)を開き、最初の管理者を登録します。
2. ログイン後に `?` でガイドを開き、`Esc` で閉じます。
3. `Ctrl+C` で停止します。次回は同じフォルダーで `eye dev` を実行します。

## Dayeye Cloud のプレビューを取り込む

既存のプレビューを使う場合は `eye new` を省きます。コンソールの URL とアプリ ID を指定し、ブラウザーでログインを承認して新しいフォルダーに取り込みます。

```sh
eye login <cloud-url>
eye pull <app-id> ./my-app
cd my-app
eye dev
```

> 元のテンプレートのソースと現在の SQLite のスナップショットが含まれます。既存のアカウントでログインできます。スナップショットは Git に含めないでください。

変更を公開する手順は[設定とデプロイ](/ja/docs/deploy)をご覧ください。
