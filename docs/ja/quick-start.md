---
slug: quick-start
order: 1
group: guide
title: クイックスタート
summary: コーディングエージェントがあれば、数分で最初の Dayeye アプリを動かせます。
---

## エージェントに環境準備から起動まで任せる

Claude Code、Codex、Cursor、OpenCode などで空のフォルダーを開き、次のプロンプトを送ってください（`<プロジェクト名>` は `my-app` のような小文字の名前に置き換えます）：

```prompt
まず https://dayeye.dev/llm.txt を読んで、この PC に Go、Node.js、pnpm、eye CLI が入っているか確認し、足りないものを入れてください。次に eye new <プロジェクト名> でプロジェクトを作成して eye dev を起動し、ローカル画面が開くことを確認したら、最初の管理者アカウントを作成する URL を教えてください。
```

## 自分でコマンドを実行する場合

手動で実行する場合は次のツールを用意してください：

- Go・Node.js・pnpm
- `eye` CLI（macOS / Linux では下の 1 行目でインストールできます）

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
eye new my-app
cd my-app
eye dev
```

1. ブラウザーで [http://127.0.0.1:5173](http://127.0.0.1:5173) を開き、最初の管理者アカウントを作成します。
2. ログイン後、左下のサイドバーで「Settings」の上にある **Get Help**（中国語では「帮助文档」）をクリックすると、最新のオンラインドキュメントが新しいタブで開きます。
3. 停止するときはターミナルで `Ctrl+C` を押し、再開するときはプロジェクトフォルダーで `eye dev` を実行します。

> お使いの環境向けの配布バイナリがまだない場合は、[GitHub のビルド手順](https://github.com/2013xile/dayeye#quick-start) に沿ってエージェントにビルドしてもらえます。

## Dayeye Cloud のプレビューから開発を続ける

最初に Dayeye Cloud で空のアプリを試した場合は、ソースコードとデータスナップショットを手元に取得して開発を続けられます。コンソールのアプリ ID を置き換えて実行してください：

```sh
eye login https://cloud.dayeye.dev
eye pull <アプリ ID> ./my-app
cd my-app
eye dev
```

`eye login` を実行すると承認用リンクと確認コードが表示されるので、ブラウザーで承認してください。

> `eye pull` は初期テンプレートのソースコードと Cloud 上の SQLite スナップショットを取得します。元の管理者アカウントでログインでき、スナップショットは Git にコミットしないでください。

公開の準備ができたら、[設定とデプロイ](/ja/docs/deploy)に進んでください。
