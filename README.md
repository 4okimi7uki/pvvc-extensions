# pvvc-extensions

[pvvc](https://github.com/4okimi7uki/pvvc) の公式拡張機能をまとめたリポジトリです。

## インストール

```bash
pvvc extension install 4okimi7uki/pvvc-extensions/<name>
pvvc extension install 4okimi7uki/pvvc-extensions/<name> --pin v0.1.0   # バージョンを固定
pvvc extension upgrade <name>                                            # 最新に上げる
```

## 拡張機能

| 名前 | 種類 | 内容 |
| --- | --- | --- |
| [echo](echo) | notify | 受け取ったデータの概要を表示する（サンプル）。`pvvc report --notify=echo` |
| [donut](donut) | command（隠し） | ピンクのアイシングとスプレーがのったドーナツが回る。`pvvc donut` |
| [post](post) | command | 自分で書いた文面を Slack に投稿する（書き方は [mrkdwn](post/README.md#書き方mrkdwn)）。`pvvc post slack --text "..."`（標準入力からも可） |

## 拡張機能を追加する

1. `<name>/` に `main.go` と `pvvc-extension.json` を置く（[echo](echo) を参照）
   - SDK: [`github.com/4okimi7uki/pvvc/pkg/pvvcsdk`](https://github.com/4okimi7uki/pvvc/tree/main/pkg/pvvcsdk)
   - `pvvc-extension.json` の `name` はディレクトリ名と同じにする
   - `"hidden": true` にした command は、help や補完に出ない隠しコマンドになる
   - pvvc のシークレットが要るときは `"secrets": ["slack.webhook_url"]` のように書く。
     インストール時に利用者が許可すると、`SLACK_WEBHOOK_URL` などの環境変数で渡される（pvvc v2 以降）
2. 手元で試す

   ```bash
   go build -o <name>/pvvc-<name> ./<name>
   pvvc extension install ./<name>
   ```

3. タグ `<name>/vX.Y.Z` を push すると、[Release extension](.github/workflows/release.yml) が
   macOS (arm64 / amd64)・Linux (amd64 / arm64)・Windows (amd64) 向けにビルドしてリリースを作る

   ```bash
   git tag <name>/v0.1.0
   git push origin <name>/v0.1.0
   ```

リリースには次のアセットが載ります（`pvvc extension install` がこの名前で探します）。

| アセット | 内容 |
| --- | --- |
| `pvvc-extension.json` | マニフェスト（`version` はタグに合わせて書き換え） |
| `pvvc-<name>_<GOOS>_<GOARCH>[.exe]` | 実行ファイル |
| `checksums.txt` | SHA-256。インストール時に照合する |
