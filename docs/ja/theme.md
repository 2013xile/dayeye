---
slug: theme
order: 3
group: guide
title: テーマと配色
summary: shadcn テーマを選ぶか、言葉で配色や雰囲気を伝えてエージェントに反映してもらいます。
---

## テーマの参考を選ぶ

Dayeye は Tailwind CSS v4 と shadcn/ui を採用しており、色や角丸のトークンは `client/ui/theme.css` にまとまっています。CSS を手書きする必要はありません：

- [shadcn.io](https://shadcn.io/) や [tweakcn.com](https://tweakcn.com/) で気に入ったテーマを見つけ、ページ URL・CSS 変数・インストールコマンドをコピーします。
- Google や GitHub で `shadcn theme linear`、`shadcn theme warm`、`shadcn theme blue` のように検索するのも手軽です。
- リンクを探さず、「青アクセント、控えめな角丸、表はコンパクト」のように言葉で伝えても構いません。

## エージェントに反映を頼む

```prompt
<テーマの URL・CSS 変数・または希望する配色と雰囲気> を参考に、この Dayeye アプリのテーマ配色を調整してください。ライトモードとダークモードの両方でコントラストを保ち、既存のコンポーネント構成は崩さずに、変更後ブラウザーで両テーマを確認してください。
```

## ライトとダークを確認する

アプリ内蔵の `Preferences Panel` でライト・ダーク・システム連動を切り替えられます。見づらい箇所があれば、スクリーンショットをエージェントに見せて微調整を依頼してください。

```ui
preferences
```
