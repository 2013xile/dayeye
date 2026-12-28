---
slug: theme
order: 3
title: テーマと配色の変更
summary: 共通の配色を一か所で変更し、ライトモードとダークモードで見え方を確かめます。
---

## 好みのスタイルを選ぶ

[shadcn.io](https://shadcn.io/) や [tweakcn.com](https://tweakcn.com/) を見て回るか、`shadcn theme <キーワード>` で検索します。イメージを言葉で伝えるだけでも構いません。

## テーマを反映する

Dayeye は Tailwind CSS v4 と shadcn/ui を使っています。`client/ui/theme.css` にある `--primary` と `--primary-foreground` は、主ボタンの背景色と文字色を決めるトークンです。

```prompt
<テーマの URL、CSS 変数、または希望のイメージ> に合わせて、client/ui/theme.css のライト・ダーク両方のトークンを調整してください。既存のコンポーネントはそのまま使い、ボタンの文字、フォーカス枠、サイドバーの選択項目のコントラストを確認してください。
```

## 両方のモードで確認する

設定でライトとダークを切り替えます。フォーム内を Tab キーで移動し、フォーカス枠やエラー表示が見えるか確かめます。端末の設定に合わせるには「システム」に戻します。
