---
slug: theme
order: 3
group: guide
title: テーマと配色
summary: 気に入った shadcn テーマを選ぶか、言葉で雰囲気を伝えるだけでエージェントが配色を整えます。
---

## まずは好みのスタイルを探す

Dayeye は Tailwind CSS v4 と shadcn/ui を採用しており、色や角丸のトークンは `client/ui/theme.css` にまとまっています。CSS を書く必要はありません：

- [shadcn.io](https://shadcn.io/) や [tweakcn.com](https://tweakcn.com/) を見て、気に入ったテーマのページ URL・CSS 変数・インストールコマンドをコピーします。
- Google や GitHub で `shadcn theme linear`、`shadcn theme warm`、`shadcn theme blue` のようにキーワード検索するのも手軽です。
- リンクを探さず、「落ち着いた青アクセント、控えめな角丸、表はコンパクトに」と言葉で伝えるだけでも構いません。

## エージェントに反映を頼む

```prompt
<テーマの URL・CSS 変数・または希望する配色と雰囲気> を参考に、この Dayeye アプリのテーマ配色を調整してください。ライトモードとダークモードの両方でコントラストを保ち、既存のコンポーネント構成は崩さずに、変更後ブラウザーで両テーマを確認してください。
```

## ライトとダークを見比べる

アプリ内の「設定」からライト・ダーク・システム連動を切り替えて確認してください。見づらい箇所があれば、スクリーンショットをエージェントに見せて微調整を頼めます。
