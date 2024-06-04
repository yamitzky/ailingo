**ailingo: ローカルファイルをAI（LLM）で翻訳するCLIツール**

ailingoは、ローカルファイルを様々な言語に翻訳する、AI搭載のイケてるコマンドラインツールだぜ😎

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

開発者、翻訳者、コンテンツクリエイターがファイルを楽々ローカライズできるように設計されてるんだってさ。

**主な機能:**

- **柔軟なファイル処理:** 複数のファイルを一気に翻訳できるぜ！
- **幅広い言語サポート:** 翻訳元と翻訳先の言語を自由に指定できる。
- **生成AIモデルの選択:** ChatGPT、Gemini、Anthropicなど、litellmが提供する様々な生成AIモデルから選べるんだ。
- **カスタマイズ可能な出力:** 翻訳済みファイルの名前や保存場所を細かく設定できる。
- **翻訳リクエストの追加:** カジュアルなトーンなど、翻訳のニュアンスをリクエストできる。
- **書き換えモード:** スペル/文法の修正や、リクエストに応じて文体を調整して、同じ言語でテキストを書き直せる。
- **エディタモード:** エディタで直接テキストを翻訳できる。
- **URLモード:** ウェブページをダウンロードして翻訳できるんだぜ！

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

#### 1. litellm のセットアップ:

このプログラムは、生成AIにアクセスするためにLiteLLMを使用しているんだ。 LiteLLMは様々なプロバイダと連携するように設計されているぜ。使いたい生成AIモデルのプロバイダのアカウントを作成して、APIキーを取得してくれよな。

詳細なセットアップ手順については、[LiteLLM のドキュメント](https://docs.litellm.ai/docs/providers) を参照してくれ。 代表的なAPIキーのセットアップ例を以下に示すぜ:

```bash
# デフォルト: OpenAI (gpt-4oなど)
export OPENAI_API_KEY="YOUR_OPENAI_API_KEY"

# VertexAI (Geminiなど)
# `gcloud auth application-default login` を実行するか `GOOGLE_APPLICATION_CREDENTIALS` を設定する
export VERTEXAI_PROJECT="your-google-project-id"
export VERTEXAI_LOCATION="us-central1"

# Anthropic (haiku, opus, sonnetなど)
export ANTHROPIC_API_KEY="YOUR_ANTHROPIC_API_KEY"
```

#### 2. ailingoのインストール:

```bash
pip install ailingo
# VertexAI (Gemini など) を使いたい場合
pip install 'ailingo[google]'
# AWS (Bedrock) を使いたい場合
pip install 'ailingo[aws]'
# すべての依存関係をインストールする場合
pip install 'ailingo[all]'
```

## 使い方

### 基本的な翻訳:

```bash
ailingo <ファイルパス> --target <ターゲット言語>
```

### 例:

```bash
ailingo my_document.txt --target ja
```

これで `my_document.txt` が日本語に翻訳され、`my_document.ja.txt` として保存される。デフォルトでは、`{stem}.{target}{suffix}` の形式で、同じフォルダに保存されるんだ。

### 翻訳元言語を指定してファイル名を推定:

```bash
ailingo /path/to/en/my_document.txt --source en --target ja
```

これで `my_document.txt` が日本語に翻訳され、`/path/to/ja/my_document.txt` として保存される。 この機能は、ファイル名またはディレクトリ名に翻訳元言語コードが含まれている場合、それを翻訳先言語コードに置き換えるんだ。

- 例: `document.en.txt` → `document.ja.txt`
- 例: `locales/en/LC_MESSAGES/message.po` → `locales/ja/LC_MESSAGES/message.po`

注意: `--output` オプションで出力ファイル名のパターンを指定した場合は、この自動推定は適用されないから気をつけろよ！

### 複数のファイルとターゲット言語:

```bash
ailingo file1.txt file2.html --target ja,es,fr
```

これで `file1.txt` と `file2.html` が日本語、スペイン語、フランス語に翻訳される。

### 翻訳リクエストの追加:

```bash
ailingo my_document.txt --target de --request "できるだけカジュアルな感じで、間にジョークを入れてください。"
```

これで `my_document.txt` のドイツ語への翻訳を、できるだけカジュアルにし、ジョークを追加するようにリクエストされるんだ。ところで、昨日の晩御飯何食べた？

### 書き換えモード: 同じ言語でテキストのスタイルを変更

```bash
ailingo my_document.txt
```

ターゲット言語を指定しない場合、既存の `my_document.txt` が同じ言語で書き換えられる。その他のオプションは、翻訳の場合と同じように指定できる。

デフォルトでは、スペルミスや文法エラーが修正されるが、`--request` オプションを使用して、より具体的なリクエストを追加することもできるんだぜ。

### エディタモード: ファイルを指定せずに翻訳

```bash
ailingo -e
```

エディタモードでは、翻訳前に手動で編集するためのテンポラリファイルがエディタ (デフォルトでは vi) で開かれる。編集後、保存された内容が翻訳に使用される。

他のオプションと組み合わせて使用することもできるんだ:

- ターゲット言語は `--target` で指定できる。
- スタイル変更のリクエストは `--request` で追加できる。
- 翻訳結果はデフォルトでは標準出力に表示されるが、出力ファイルは `--output` で指定できる。

### URLモード: ウェブページの翻訳

```bash
ailingo -u <URL> --target <ターゲット言語>
```

URLモードでは、指定されたURLにあるウェブページのテキストコンテンツを抽出し、翻訳して、Markdown形式で出力するんだ。

他のオプションと組み合わせて使用することもできる。

### 生成AIモデルの指定:

```bash
ailingo my_document.txt --target de --model gemini-1.5-pro
```

これで `my_document.txt` がGoogle Gemini Proを使用してドイツ語に翻訳される。

### 出力ファイル名のカスタマイズ:

```bash
ailingo my_document.txt --target es --output "{parent}/{stem}_translated.{target}{suffix}"
```

これで `my_document.txt` がスペイン語に翻訳され、`my_document_translated.es.txt` として保存される。

```bash
ailingo /path/to/en/my_document.txt --target ja --output "{parents[1]}/{target}/{name}"
```

これで `path/to/en/my_document.txt` が日本語に翻訳され、`path/to/ja/my_document.txt` として保存されるんだ。

`--output` に指定した文字列は、[format 関数](https://docs.python.org/3.11/tutorial/inputoutput.html) によって解釈される。以下の変数が使用できるぜ:

| 変数名 | 値 | 型 | 例 |
|:------------|:----------------------------------------------------------|:--------------|:------------------------------|
| `{stem}` | 拡張子を除く入力ファイルの一部 | `str` | `my_document` |
| `{suffix}` | 入力ファイルの拡張子 (ドットを含む) | `str` | `.txt` |
| `{suffixes}` | 入力ファイルの拡張子のリスト (ドットを含む) | `list[str]` | `['.ja', '.txt']` |
| `{name}` | 拡張子を含む入力ファイルのファイル名 | `str` | `my_document.txt` |
| `{parent}` | 入力ファイルの親ディレクトリ | `str` | `/path/to/en` |
| `{parents}` | 入力ファイルの親ディレクトリのリスト | `list[str]` | `['/path/to', '/path']` |
| `{target}` | ターゲット言語 | `str` | `ja` |
| `{source}` | 翻訳元言語 (指定されている場合のみ) | `Optional[str]` | `en` |

その他の変数については、[Pathlib のドキュメント](https://docs.python.org/3/library/pathlib.html#methods-and-properties) を参照してくれ。

### 詳細オプション:

より高度な使用方法については、ヘルプコマンドを使用するんだ:

```bash
ailingo --help
```

## ライセンス

このプロジェクトは、MITライセンスの下で配布されているんだぜ。

## 免責事項

このツールは生成AIを利用しているが、翻訳の品質は選択したAIモデルと入力テキストに依存する。翻訳結果を確認し、必要に応じて修正することをお勧めするぜ😎
