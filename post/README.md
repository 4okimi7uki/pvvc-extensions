# post

自分で書いた文面を Slack に投稿するコマンド型の拡張機能です。データは取りません。レポートそのものを送るときは `pvvc report --notify` を使います。

```bash
pvvc extension install 4okimi7uki/pvvc-extensions/post   # Webhook URL を渡すか聞かれる
pvvc post slack --text "Released v2.0.0"
pvvc get --fields date,pv --format csv | pvvc post slack   # --text が無ければ標準入力から読む
```

- Webhook URL は pvvc の `slack.webhook_url` を使います。インストール時に許可すると、`SLACK_WEBHOOK_URL` で渡されます
- 本文は前後の空白を落として 1 件のメッセージとして送ります。空のとき、40,000 文字を超えるときは終了コード 2 で止まります
- Slack のエラー（5xx）と通信エラーは 3 回まで送り直します

## 書き方（mrkdwn）

本文は Markdown ではなく Slack の mrkdwn で書きます。AI に文面を考えてもらうときも、この形で書くように伝えてください（`pvvc post slack --help` にも同じ表があります）。

| 書きたいもの | mrkdwn                         | Markdown との違い                   |
| ------------ | ------------------------------ | ----------------------------------- |
| 太字         | `*太字*`                       | `**太字**` ではない                 |
| 斜体         | `_斜体_`                       |                                     |
| 打ち消し線   | `~消す~`                       | `~~消す~~` ではない                 |
| リンク       | `<https://example.com\|文字>` | `[文字](url)` ではない              |
| コード       | `` `code` ``、3 つのバッククォートで囲んだブロック |                 |
| 引用         | `> 文`                         |                                     |
| 箇条書き     | `- 項目`                       | 記法はなく、ただの文字として出る   |
| 見出し       | なし                           | `*太字*` の 1 行で代わりにする     |
| 表           | なし                           | コードブロックで列をそろえる       |
| 記号         | `&` `<` `>` は `&amp;` `&lt;` `&gt;` | リンクの `<...>` は除く       |

```text
*Weekly summary*
- PV: 1,234,567 (+3.2%)
- Cost/PV: ¥0.0123
<https://example.com/report|詳しいレポート>
```
