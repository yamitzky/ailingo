# ailingo: ローカルファイルを生成AI（LLM）を使って翻訳するCLIツール

**ailingo**は、ローカルファイルをさまざまな言語に翻訳するために生成AIを使用するコマンドラインインターフェース（CLI）ツールです。

<p align="center">
    <a href="https://github.com/yamitzky/ailingo/releases" target="_blank">
        <img alt="リリース" src="https://img.shields.io/github/v/release/yamitzky/ailingo"></a>
    <a href="https://github.com/yamitzky/ailingo/actions/workflows/check_diffs.yml" target="_blank">
        <img alt="CI" src="https://github.com/yamitzky/ailingo/actions/workflows/lint.yml/badge.svg"></a>
    <a href="https://opensource.org/licenses/MIT" target="_blank">
        <img alt="MITライセンス" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

<p align="center">
  <a href="./README.md">English</a> |
  <a href="./README.ja.md">日本語</a> |
  <a href="./README.zh-CN.md">简体中文</a> |
  <a href="./README.zh-TW.md">繁体中文</a> |
  <a href="./README.es.md">Español</a>
</p>

## 概要

開発者、翻訳者、コンテンツクリエイターが効率的にファイルをローカライズすることを目的としています。

**主要機能:**

- **柔軟なファイル処理:** 複数のファイルを一度に翻訳します。
- **広範な言語サポート:** ソース言語とターゲット言語を自由に指定できます。
- **生成AIモデルの選択:** ChatGPT、Gemini、Anthropicなど、litellmを通じて利用可能な様々な生成AIモデルから選べます。
- **カスタマイズ可能な出力:** 翻訳ファイルの名前や保存場所を制御できます。
- **翻訳リクエストの追加:** カジュアルなトーンなど、翻訳に対するニュアンスの