# ailingo: ローカルファイルを生成AI（LLM）で翻訳するCLIツール

**ailingo** は、生成AIを使用してローカルファイルをさまざまな言語に翻訳するコマンドラインインターフェース（CLI）ツールです。

<p align="center">
    <a href="https://github.com/yamitzky/ailingo/releases" target="_blank">
        <img alt="Releases" src="https://img.shields.io/github/v/release/yamitzky/ailingo"></a>
    <a href="https://github.com/yamitzky/ailingo/actions/workflows/check_diffs.yml" target="_blank">
        <img alt="CI" src="https://github.com/yamitzky/ailingo/actions/workflows/lint.yml/badge.svg"></a>
    <a href="https://opensource.org/licenses/MIT" target="_blank">
        <img alt="MIT License" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

<p align="center">
  <a href="./README.md">English</a> |
  <a href="./README.ja.md">日本語</a> |
  <a href="./README.zh-CN.md">简体中文</a> |
  <a href="./README.zh-TW.md">繁体中文</a> |
  <a href="./README.es.md">Español</a>
</p>

## 概要

開発者、翻訳者、コンテンツ作成者が、ファイルを効率的にローカライズできるように設計されています。

**主な機能:**

- **柔軟なファイル処理:** 複数のファイルを一度に翻訳できます。
- **幅広い言語サポート:** 出典言語とターゲット言語を自由に指定できます。
- **生成AIモデルの選択:** ChatGPT、Gemini、Anthropicなど、litellmで利用可能なさまざまな生成AIモデルから選択できます。
- **カスタマイズ可能な出力:** 翻訳されたファイルの名前と保存場所を制御できます。
- **翻訳リクエストの追加**: カジュアルな口調など、翻訳のニュアンスに関するリクエストを追加できます。
- **書き換えモード**: 同一言語でスペル/文法の修正や、要求に応じて書き方を調整します。
- **エディタモード**: エディタで直接テキストを翻訳します。
- **URLモード**: ウェブページをダウンロードして翻訳します。 

## インストール

### 前提条件:

- Python 3.11

## クイックスタート:

```bash
export OPENAI_API_KEY="YOUR_OPENAI_API_KEY"
pip install ailingo
ailingo my_document.txt --target ja
```

### 詳細なセットアップ手順:

#### 1. litellmの設定:

このプログラムは、生成AIにアクセスするためにLiteLLMを使用しています。LiteLLMは、さまざまなプロバイダで動作するように設計されています。使用する生成AIモデルのプロバイダでアカウントを作成し、APIキーを取得してください。

詳しいセットアップ手順については、[LiteLLMのドキュメント](https://docs.litellm.ai/docs/providers)を参照してください。以下は、一般的なAPIキーを設定する例です。

```bash
# デフォルト: OpenAI (gpt-4oなど)
export OPENAI_API_KEY="YOUR_OPENAI_API_KEY"

# VertexAI (Geminiなど)
# `gcloud auth application-default login`を実行するか、`GOOGLE_APPLICATION_CREDENTIALS`を設定します
export VERTEXAI_PROJECT="your-google-project-id"
export VERTEXAI_LOCATION="us-central1"

# Anthropic (haiku、opus、sonnetなど)
export ANTHROPIC_API_KEY="YOUR_ANTHROPIC_API_KEY"
```

#### 2. ailingoのインストール:

```bash
pip install ailingo
# VertexAI (Geminiなど) を使用する場合
pip install 'ailingo[google]'
# AWS (Bedrock) を使用する場合
pip install 'ailingo[aws]'
# またはすべての依存関係をインストールする
pip install 'ailingo[all]'
```

## 使用方法

### 基本的な翻訳:

```bash
ailingo <ファイルパス> --target <ターゲット言語>
```

### 例:

```bash
ailingo my_document.txt --target ja
```

これにより、`my_document.txt` が日本語に翻訳され、`my_document.ja.txt` として保存されます。デフォルトでは、`{stem}.{target}{suffix}` の形式で、同じフォルダに保存されます。

### 出典言語を指定してファイル名を推定:

```bash
ailingo /path/to/en/my_document.txt --source en --target ja
```

これにより、`my_document.txt` が日本語に翻訳され、`/path/to/ja/my_document.txt` として保存されます。この機能は、ファイル名またはディレクトリ名に出典言語コードが含まれている場合、そのコードをターゲット言語コードに置き換えます。

- 例: `document.en.txt` → `document.ja.txt`
- 例: `locales/en/LC_MESSAGES/message.po` → `locales/ja/LC_MESSAGES/message.po`

注: `--output` オプションで出力ファイル名パターンを指定した場合、この自動推定は適用されません。

### 複数のファイルとターゲット言語:

```bash
ailingo file1.txt file2.html --target ja,es,fr
```

これにより、`file1.txt` と `file2.html` が日本語、スペイン語、フランス語に翻訳されます。

### 翻訳リクエストの追加指定:

```bash
ailingo my_document.txt --target de --request "できるだけカジュアルにしてください。間にジョークをいくつか入れてください。"
```

これにより、`my_document.txt` をドイツ語に翻訳する際に、できるだけカジュアルにし、ジョークをいくつか入れるように要求します。

### 書き換えモード: 同一言語でテキストのスタイルを変更

```bash
ailingo my_document.txt
```

ターゲット言語を指定しない場合、既存の `my_document.txt` は同一言語で書き換えられます。他のオプションは、翻訳の場合と同じように指定できます。

デフォルトでは、スペルミスと文法エラーを修正しますが、`--request` オプションを使用して、より具体的な要求を追加することもできます。

### エディタモード: ファイルを指定せずに翻訳

```bash
ailingo -e
```

エディタモードでは、翻訳前に手動で編集するために、一時ファイルがエディタ（デフォルトではvi）で開かれます。編集後、保存された内容が翻訳に使用されます。

他のオプションを組み合わせて使用できます。

- ターゲット言語は `--target` で指定できます。
- スタイル変更のリクエストは `--request` で追加できます。
- 翻訳結果はデフォルトでは標準出力に表示されますが、`--output` で出力ファイルを指定できます。

### URLモード: ウェブページの翻訳

```bash
ailingo -u <URL> --target <ターゲット言語>
```

URLモードでは、ailingoは指定されたURLのウェブページのテキストコンテンツを抽出し、翻訳してMarkdown形式で出力します。

他のオプションを組み合わせて使用できます。

### 生成AIモデルの指定:

```bash
ailingo my_document.txt --target de --model gemini-1.5-pro
```

これにより、`my_document.txt` がGoogle Gemini Proを使用してドイツ語に翻訳されます。

### 出力ファイル名のカスタマイズ:

```bash
ailingo my_document.txt --target es --output "{parent}/{stem}_translated.{target}{suffix}"
```

これにより、`my_document.txt` がスペイン語に翻訳され、`my_document_translated.es.txt` として保存されます。

```bash
ailingo /path/to/en/my_document.txt --target ja --output "{parents[1]}/{target}/{name}"
```

これにより、`path/to/en/my_document.txt` が日本語に翻訳され、`path/to/ja/my_document.txt` として保存されます。

`--output` に指定された文字列は、[format function](https://docs.python.org/3.11/tutorial/inputoutput.html) によって解釈されます。次の変数が使用できます。

| 変数名 | 値 | タイプ | 例 |
|:------------|:----------------------------------------------------------|:--------------|:------------------------------|
| `{stem}` | 入力ファイルの拡張子を除く部分 | `str` | `my_document` |
| `{suffix}` | 入力ファイルの拡張子（ドットを含む） | `str` | `.txt` |
| `{suffixes}` | 入力ファイルの拡張子のリスト（ドットを含む） | `list[str]` | `['.ja', '.txt']` |
| `{name}` | 入力ファイルのファイル名（拡張子を含む） | `str` | `my_document.txt` |
| `{parent}` | 入力ファイルの親ディレクトリ | `str` | `/path/to/en` |
| `{parents}` | 入力ファイルの親ディレクトリのリスト | `list[str]` | `['/path/to', '/path']` |
| `{target}` | ターゲット言語 | `str` | `ja` |
| `{source}` | 出典言語（指定されている場合のみ） | `Optional[str]` | `en` |

他の変数については、[Pathlibのドキュメント](https://docs.python.org/3/library/pathlib.html#methods-and-properties) を参照してください。

### 詳細なオプション:

より高度な使用方法については、ヘルプコマンドを使用してください。

```bash
ailingo --help
```

## ライセンス

このプロジェクトはMITライセンスの下で配布されています。

## 免責事項

このツールは生成AIを利用していますが、翻訳の品質は選択されたAIモデルと入力テキストに依存します。翻訳結果を確認し、必要に応じて修正することをお勧めします。
