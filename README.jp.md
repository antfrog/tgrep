# tgrep

[English](README.md) · [한국어](README.kr.md) · 日本語

`tgrep` で原文を検索し、対応する訳文を前後の文脈とともに確認できます。
[Kubernetes のドキュメント](https://github.com/kubernetes/website)を翻訳しているときに、同じ用語がほかのページでどう訳されているかをまとめて調べるために作りました。

[検索から翻訳ファイルを開くまでの GIF を見る](assets/tgrep-demo.gif)

## インストール

macOS と Linux では Homebrew でインストールできます。

```sh
brew install antfrog/tap/tgrep
```

Homebrew が Apple Silicon・Intel Mac または Linux の ARM64・x86_64 に対応するビルド済みバイナリをダウンロードします。

### ソースからインストールする

リポジトリをクローンし、Go 1.23 以降と C コンパイラでビルドしてインストールします。

```sh
GOBIN="$HOME/.local/bin" go install ./cmd/tgrep
```

リポジトリ内の `./tgrep` を直接実行することもできます。このコマンドは `bin/tgrep` をビルドし、現在の作業ディレクトリで実行します。テストは `go test ./...` で実行できます。

## 検索する

各言語のディレクトリに同じ相対パスで文書を置きます。たとえば、原文が `en/guide/setup.md` なら、翻訳は `ko/guide/setup.md` や `ja/guide/setup.md` に置きます。

```sh
cd docs
tgrep 'sign in'
```

上下キーで結果を選ぶと、上部に原文と各翻訳が表示されます。英語の原文を検索すると、日本語のプレビューでは比較画面で開く行が強調表示されます。`setup` などパスの一部や原文の行番号を入力すると、結果を絞り込めます。`Esc` で検索を終了します。

検索語を指定せずに `tgrep` を実行すると、これまでの検索履歴から選ぶか新しい検索語を入力できる検索（履歴）画面が先に開きます。`Enter` で選択中の検索語（一致する履歴がなければ入力した検索語）を検索し、`Tab` で選択中の検索語を入力欄にコピーして編集でき、`Alt-Enter` で入力した検索語をそのまま検索します。検索語なしで起動した場合は、検索結果で `Esc` を押すと検索画面に戻り、そこで `Esc` を押すと終了します。検索語を指定して起動した場合は、検索結果で `Esc` を押すとそのまま終了します。

![setup で結果を絞り込み、6 行目を英語・韓国語・日本語でプレビューする画面](assets/tgrep-search.png)

検索語には大文字と小文字を区別しない拡張正規表現を使えます。翻訳が一つ以上ある原文が検索対象です。隠しパスと Git の除外規則に該当する未追跡ファイルはスキップします。

バッククォート 3 個以上で囲んだコードブロックは検索対象から除外します。ブロック以降の本文は元の行番号で表示されます。

## 左右に並べて比較する

検索結果で **`F1`** を押すと、左に原文、右に最初の翻訳が開きます。**`F2`** は 2 番目の翻訳を開きます。たとえば `TGREP_TARGET_LANGS=ko,ja` なら `F1` は韓国語、`F2` は日本語です。この操作には `WinScrolled` イベントに対応した `vim`（Vim 9 など）が `PATH` 上に必要です。

比較画面を開くと、原文と翻訳の両方で、最初に入力した検索パターンに一致する箇所が強調表示されます。

![Vim で英語の原文と韓国語訳の 6 行目を左右に並べた画面](assets/tgrep-compare.png)

- 最初は両方のペインが連動します。長い行は各ペインの幅で折り返され、上下キーで画面上の 1 行ずつ、Page Up・Page Down で 1 ページずつ移動できます。
- 別々に読みたいときは `s` を押し、左キー（`Ctrl-h`）で原文、右キー（`Ctrl-l`）で翻訳を選んでスクロールします。もう一度 `s` を押すと、選択中のペインの位置から連動を再開します。
- `Esc` で元の検索結果に戻ります。

英語の原文と日本語訳を比較するときは、検索結果の直前にある共通のアンカーか対応する Markdown 見出しを基準に、段落の順番と段落内の行番号を合わせます。対応するアンカーや見出しがなければ、文書の先頭から数えます。原文で見つかった行が日本語の段落の長さを超える場合は、その段落の最終行を表示します。連動スクロールでは、最初に合わせた行番号の差を保ちます。

## 翻訳を直接編集する

検索結果で **`Enter`** を押すと、`TGREP_TARGET_LANGS` の順で最初に見つかった翻訳が `$EDITOR`（既定は `vi`）で開きます。下の例では、英語の原文で見つけた 6 行目の韓国語訳を Vim で編集しています。

![Vim の挿入モードで ko/guide/setup.md の 6 行目にあるログイン手順を修正した画面](assets/tgrep-edit.png)

vi、Vim、Neovim、nano、Emacs、VS Code では選択した行に移動します。それ以外のエディターにはファイルのパスを渡します。

## 設定

`~/.config/tgrep/config` に既定値を設定できます。zsh があれば zsh で、なければ `/bin/sh` で読み込みます。以下の例はどちらのシェルでも使えます。

```sh
TGREP_DOCS_DIR="$HOME/kubernetes/website/content"
TGREP_ORIGIN_LANG=en
TGREP_TARGET_LANGS=ko,ja
TGREP_ENTER_ACTION=edit
```

検索を始める前に、原文と設定したすべての翻訳言語のディレクトリを確認します。見つからないディレクトリがあると、そのパスを表示して終了します。英語の原文と韓国語訳だけがある場合は、設定ファイルに `TGREP_TARGET_LANGS=ko` を指定してください。

| 設定項目 | 既定値 | 説明 |
| --- | --- | --- |
| `TGREP_DOCS_DIR` | `.` | 言語別ディレクトリを格納する親ディレクトリ。相対パスは現在の作業ディレクトリを基準に解決されます。 |
| `DOCS_{LANGCODE}_ROOT` | `TGREP_DOCS_DIR/<lang>` | 原文または翻訳の言語別ディレクトリ。相対パスは `TGREP_DOCS_DIR` が基準です。`pt-BR` には `DOCS_PT_BR_ROOT` を使います。 |
| `TGREP_ORIGIN_LANG` | `en` | 検索対象となる原文の言語。 |
| `TGREP_TARGET_LANGS` | `ko,ja` | プレビューする翻訳の言語。複数指定する場合はコンマで区切ります。 |
| `TGREP_ENTER_ACTION` | `edit` | Enter キーの動作。`edit` は最初に見つかった翻訳ファイルを `$EDITOR`（既定は `vi`）で開きます。`print` は原文のパス、行番号、一致した行の内容を出力します。 |
| `TGREP_HISTORY_FILE` | `$XDG_STATE_HOME/tgrep/history` または `~/.local/state/tgrep/history` | 最近の検索語を保存するファイル。 |
| `TGREP_BEFORE_LINES` | `3` | 該当行の前に表示する行数（0 以上）。 |
| `TGREP_AFTER_LINES` | `3` | 該当行の後に表示する行数（0 以上）。 |
| `TGREP_BEFORE_LINES_{LANGCODE}` | `TGREP_BEFORE_LINES` の値 | 言語別の前の行数。たとえば `pt-BR` では `TGREP_BEFORE_LINES_PT_BR=1` で前の 1 行を表示します。 |
| `TGREP_AFTER_LINES_{LANGCODE}` | `TGREP_AFTER_LINES` の値 | 言語別に後ろの行数を指定します。例：`TGREP_AFTER_LINES_KO=5` で韓国語の後ろ 5 行を表示。 |

たとえば、韓国語訳が別のリポジトリにある場合は `DOCS_KO_ROOT="$HOME/website-ko/content"` を設定します。英語の原文 `en/guide/setup.md` に対応する韓国語訳は `$HOME/website-ko/content/guide/setup.md` から読み込まれます。

環境変数に空でない値を指定すると、その実行時は設定ファイルの値よりも優先されます。たとえば、親ディレクトリと原文の言語には設定ファイルの値を使い、日本語訳だけを表示するには、次のように実行します。

```sh
TGREP_TARGET_LANGS=ja tgrep 'sign in'
```

## ライセンス

[MIT ライセンス](LICENSE)
