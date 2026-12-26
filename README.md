# suzico

**Su**mmari**zi**ng **Co**ding Activities

suzico は、Git や任意のコマンドから作業状態を定期収集し、コーディングエージェントがまとめた「いまやっていること」をブラウザに表示するツールです。

## 起動

Go 1.25 以降で `go build -buildvcs=false -o suzico .` を実行します。Windows では出力名を `suzico.exe` にします。実行ファイルを PATH に置き、作業リポジトリで次を実行します。

```sh
suzico init
```

`.suzico/config.toml` の `[summarizer].command` にエージェントの起動コマンドを設定し、同じディレクトリで `suzico` を起動します。ブラウザで `http://127.0.0.1:8765/` を開くと、最新の要約が自動で表示されます。OBS で使う場合は、同じ URL をブラウザソースに指定します。

`.suzico/config.toml` は自動で読み込まれます。別の TOML を使う場合は `suzico -config <path>` を指定します。相対パスの基準は起動時のカレントディレクトリです。Git を使う場合は Git CLI、要約には設定で指定したコマンドが必要です。

`suzico --hot-reload` で起動すると、実行中に保存した TOML を次の観測・要約から使います。`-config <path>` で指定したファイルでも使えます。プロンプト、起動コマンドに渡すモデル引数、表示形式、収集設定を変更できます。実行中のコマンドには起動時点の設定を使い、TOML を読み込めない間は最後に読み込めた設定で続行します。`server.listen` の変更は再起動時に反映されます。

### 要約を端末で試す

作業リポジトリで `suzico preview` を実行すると、現在の状態を1回観測し、設定済みのエージェントの要約を標準出力に表示します。別の設定で試す場合は `suzico preview -config <path>` を使います。Markdown モードでは Markdown のテキストを表示します。プレビューの観測データは一時フォルダに保存され、終了時に削除されます。

## 設定

`command` 以外は既定値で起動できます。以下は設定できる項目の例です。

```toml
[server]
listen = "127.0.0.1:8765"
# css_file = ".suzico/style.css"

[observer]
interval = "60s"
timeout = "10s"
retention = "3h"

[observer.git]
enabled = true
dir = "."
include_diff = true

[[observer.command]]
name = "changed-files"
command = ["git", "diff", "--stat"]
dir = "."

[summarizer]
command = ["./your-agent-adapter"]
prompt = "今の作業と直近の進展を、それぞれ日本語で1行にしてください。"
format = "text"
history = 5
timeout = "45s"
```

`[[observer.command]]` は必要な数だけ追加でき、各コマンドの標準出力を保存します。`command` は実行ファイルと引数を並べた配列です。パイプなどのシェル構文を使う場合は、シェルを明示してください。Git observer はブランチ、作業ツリーの状態、直近5コミット、ステージ済みと未ステージの差分を取得します。

`.suzico/snapshots/` には収集回ごとのフォルダが作られます。初期設定では取得から3時間経つと、過去の起動分も含めて自動削除します。期限は起動時と実行中の1分ごとに確認し、要約が参照中のファイルは次回の確認に回します。`retention = "0s"` で自動削除を無効にできます。要約に使う履歴は起動ごとに初期化されます。

### 要約の書式

既定の `format = "text"` では、要約をプレーンテキストで表示します。Markdown を使う場合は、既存の `[summarizer]` に次を設定します。

```toml
format = "markdown"
prompt = "『いまの作業』を見出しにし、進展を箇条書きで2項目まで。変更したファイル名はインラインコードにしてください。"
```

見出し、強調、取り消し線、リスト、引用、表、コードを使えます。suzico は許可リストにある書式だけを表示します。リンクはラベルの文字だけを表示し、画像や埋め込みは除外します。

### 既定の表示例

カスタム CSS を設定していない場合の表示です。背景は透明で、以下の例ではブラウザの白い背景が見えています。

**テキスト**

![ブラウザの左下に2行の要約を表示](docs/suzico-text.png)

**Markdown**

![見出しと箇条書きで要約を表示](docs/suzico-markdown.png)

### カスタムCSS

既定では透明な背景に要約を下寄せで表示します。OBS ではブラウザソースの「カスタム CSS」欄を引き続き使えます。通常のブラウザでもスタイルを適用するには、設定ファイルの `[server]` に `css_file` を追加します。

```toml
[server]
css_file = ".suzico/style.css"
```

相対パスは suzico を起動したディレクトリが基準です。リモートの CSS を使う場合は、ファイルのパスの代わりに HTTP または HTTPS の URL を指定します。

```toml
[server]
css_file = "https://example.com/suzico/style.css"
```

suzico はページの読み込み時に指定した CSS を取得し、`/custom.css` から配信します。ブラウザは既定の CSS の後に適用します。取得できない場合はログにエラーを出し、既定の表示を続けます。

リモートの場合は信頼できる配信元の CSS 本体（`text/css` または `text/plain`）を指定してください。取得の上限は 1 MiB、タイムアウトは 3 秒です。別のオリジンへのリダイレクトには対応していません。CSS 内の相対 URL は suzico の `/custom.css` が基準になり、外部の画像やフォント、別の CSS の読み込みは引き続き制限されます。

CSS を編集したらページを再読み込みしてください。`css_file` のパスを変更した場合は suzico の再起動も必要です。`--hot-reload` で起動している場合はページの再読み込みだけで反映されます。

従来のカード表示を使うには、[以前のスタイル](examples/classic.css) を `.suzico/style.css` に保存してください。既存の CSS が従来の配色や余白を前提にしている場合は、そのファイルの末尾に追記できます。

| セレクター | 要素 |
| --- | --- |
| `.suzico-root` | ページのルート（`html`） |
| `.suzico-page` | ページ全体（`body`） |
| `.suzico-overlay` | 要約の表示領域 |
| `.suzico-summary` | 要約本文 |
| `.suzico-meta` | 要約下部の状態表示欄 |
| `.suzico-status` | 「更新できません」のメッセージ |

たとえば、次の CSS をファイルか OBS の「カスタム CSS」欄に書くと、半透明の背景に白い文字で表示できます。

```css
.suzico-page .suzico-overlay {
  padding: 12px;
  background: rgb(15 23 42 / 80%);
  color: white;
}

.suzico-page .suzico-summary {
  font-size: 24px;
}
```

Markdown の見出しやリストは `.suzico-summary h2` や `.suzico-summary ul` で指定できます。

## エージェントを接続する

要約コマンドはカレントディレクトリで実行され、以下の入出力を使います。

| 項目 | 受け渡し |
| --- | --- |
| システムプロンプト | `SUZICO_SYSTEM_PROMPT_FILE` が指すファイル。引数を `{system_prompt_file}` にするとファイルパス、`{system_prompt}` にすると本文に展開される |
| ユーザープロンプト | 標準入力 |
| 画面に表示する最終回答 | UTF-8 の標準出力。8 KiB まで。`format` に応じてプレーンテキストまたは Markdown |
| 進捗と診断 | 標準エラー |

エージェントの CLI がこの入出力に対応していれば直接指定できます。引数の組み立てや応答形式の変換が必要な場合はアダプターを指定します。たとえば、Codex CLI に接続する Python アダプターは次のように書けます。

```python
import json
import os
from pathlib import Path

system = Path(os.environ["SUZICO_SYSTEM_PROMPT_FILE"]).read_text(encoding="utf-8")
args = [
    "codex", "-a", "never", "exec", "--sandbox", "read-only", "--ephemeral",
    "-c", f"developer_instructions={json.dumps(system, ensure_ascii=False)}", "-",
]
os.execvp(args[0], args)
```

これを `summarize.py` に保存し、`command = ["python3", "summarize.py"]` と設定します。Windows で Python の実行ファイル名が `python` の場合は、配列の先頭を `python` にします。

## 処理の流れ

```mermaid
flowchart TD
    Config[".suzico/config.toml"] --> Start["suzico 起動"]
    Start --> Collect["Git とカスタムコマンドで状態を収集<br/>起動直後と既定で60秒ごと"]
    Collect --> Save["収集回ごとに出力と manifest.json を保存"]
    Save --> Snapshots[(".suzico/snapshots/")]
    Save -->|"要約に使える状態あり"| History["今回の起動で保存した履歴を保存期限内から選び<br/>参照先をシステムプロンプトにまとめる"]
    Config -.->|"起動コマンドとユーザープロンプト"| Agent
    History --> Agent["コーディングエージェントが要約"]
    Agent -->|"成功"| Display["表示状態を更新<br/>Markdown は許可した書式だけを表示"]
    Save -->|"保存失敗または収集の全件失敗"| Failure["最後に成功した要約を保持<br/>更新失敗を表示"]
    History -->|"要約対象なし"| Failure
    Agent -->|"失敗"| Failure
    Failure --> Display
    Start --> Server["HTTP サーバー"]
    Display --> Server
    Server --> Browser["ブラウザが / で表示ページを開き<br/>/api/summary/events から SSE で更新を受信"]
    Start --> Cleanup["起動時と1分ごとに保存期限を確認<br/>参照されていない期限切れの状態を削除"]
    Cleanup -.-> Snapshots
```

要約は1件ずつ実行します。エージェントの実行中も収集は続き、次の要約はその時点の最新の状態を使います。

## ソース構成

| 場所 | 担当 |
| --- | --- |
| `main.go` | CLI 引数と終了シグナル |
| `internal/app` | 起動・停止、収集と要約のスケジュール、要約が参照する履歴 |
| `internal/config`、`internal/workspace` | TOML の読み込み・初期化と `.suzico/` 配下のパス |
| `internal/observer` | Git とカスタムコマンドの観測 |
| `internal/snapshot` | スナップショットとマニフェストの保存・期限切れ削除 |
| `internal/summarizer`、`internal/process` | エージェントの入出力とシステムプロンプト、共通の外部プロセス実行 |
| `internal/server` | 表示状態、HTTP API、埋め込みの表示ページ |

## CI とリリース

GitHub Actions は push ごとに `gofmt` のチェック、`go test ./...`、`golangci-lint` を実行します。

リリースするコミットに `v0.1.0` のようなバージョンタグを付けて push すると、CI の通過後に GoReleaser が GitHub Release を公開します。macOS、Linux、Windows の amd64 と arm64 向けアーカイブと `checksums.txt` が添付されます。
