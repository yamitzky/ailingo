## ailingo ソースコード実装方針ドキュメント

## **1. 全体構成**

本プロジェクトは、ローカルファイルの翻訳版ファイルを自動生成するCLIツール `ailingo` を開発します。

-  **CLI:** `typer` ライブラリを用いてコマンドラインインターフェースを実装します。
-  **翻訳処理:** `litellm` ライブラリを利用し、様々な生成AIモデル(ChatGPT, Gemini, Anthropicなど)との連携を可能にします。
-  **ファイル操作:** `pathlib` ライブラリを用いてファイルの読み込み、書き込み、パス操作を行います。
-  **ログ出力:** `logging` モジュールを用いて、処理の進捗やエラーメッセージを標準出力とログファイルに出力します。
-  **型チェック:** `pyright` を使用し、静的型チェックを行います。
-  **コード整形:** `ruff` を使用し、コード整形を行います。
-  **テスト:** `pytest` を使用し、ユニットテストを行います。

## **2. モジュール構成と責務**

### **2.1. `ailingo/__init__.py`**

-  空のファイル。Python パッケージとして認識させるために配置されています。

### **2.2. `ailingo/cli.py`**

-  **責務:** コマンドラインインターフェースの定義と処理のエントリポイントを提供します。
-  `typer.Typer()` を使用してCLIアプリケーションのインスタンスを生成します。
-  `@app.command()` デコレータを使用して、`translate` コマンドを定義します。
-  `translate` コマンドは、以下の引数を受け取ります。
    -  `file_paths`: 翻訳対象のファイルパス(複数指定可能)
    -  `source_language`: 翻訳元言語(オプション)
    -  `target_languages_str`: 翻訳先言語(カンマ区切りで複数指定可能, 省略時は上書き)
    -  `model_name`: 使用する生成AIモデル名(デフォルトはgpt-4o)
    -  `output_pattern`: 出力ファイル名のパターン(デフォルトは `{parent}/{stem}.{target}{suffix}`)
    -  `overwrite`: 上書き確認をスキップするかどうか(Falseの場合、確認を求める)
    -  `request`: 翻訳リクエスト(オプション)
    -  `dryrun`: 何も変更を加えずに試行するかどうか
    -  `quiet`: 全ての出力メッセージを抑制するかどうか
-  `translate` コマンドは、`Translator` クラスのインスタンスを生成し、`translate()` メソッドを呼び出します。

### **2.3. `ailingo/file_manager.py`**

-  **責務:** ファイルの読み込み、書き込み、パス操作を提供します。
-  `read_text_file(self, file_path: str) -> str`: 指定されたパスからテキストファイルを読み込みます。
-  `check_exists(self, file_path: str) -> bool`: 指定されたパスにファイルが存在するかどうかを確認します。
-  `save_text_file(self, file_path: str, content: str) -> None`: 指定されたパスにテキストファイルを保存します。
-  `generate_path_by_pattern(self, input_path_str: str, output_pattern: str, **context) -> str`: 入力ファイルパスとパターンから出力ファイルパスを生成します。
-  `generate_path_by_replacement(self, input_path: str, source: str, target: str) -> str | None`: ファイルパスに `source` が含まれている場合、`source` を `target` に置き換えたパスを返します。含まれていない場合は `None` を返します。

### **2.4. `ailingo/llm.py`**

-  **責務:** 生成AIモデルとのインターフェースを提供します。
-  `litellm` ライブラリを使用して、様々な生成AIモデルとの通信を行います。
-  `completion(self, prompt: str | list[dict]) -> str`: 生成AIモデルにプロンプトを送信し、応答テキストを取得します。
-  `iter_completion(self, prompt: str | list[dict]) -> Iterator[str]`: 生成AIモデルにプロンプトを送信し、応答テキストをストリーミングで取得します。

### **2.5. `ailingo/translator.py`**

-  **責務:** ファイルの翻訳処理の中核部分を担います。
-  `translate(self, file_path: str, target_language: str | None = None, output_pattern: str | None = None, source_language: str | None = None, overwrite: bool = False, dryrun: bool = False, request: str | None = None, quiet: bool = False) -> None`: 指定されたファイルを読み込み、翻訳を実行し、結果を保存します。
-  `_generate_output_path(self, file_path: str, target_language: str | None, output_pattern: str | None, source_language: str | None) -> str`: 出力ファイルパスを生成します。
-  `_translate_text(self, text: str, current_text: str | None, file_path: str, source_language: str | None, target_language: str | None, request: str | None) -> str`: 指定されたテキストをLLMを使用して指定された言語に翻訳します。

### **2.6. `ailingo/utils.py`**

-  **責務:** ログ設定などのユーティリティ関数を提供します。
-  `setup_logger(name: str) -> logging.Logger`: ロガーを設定します。

## **3. 関数詳細**

### **3.1. `ailingo/cli.py - translate()`**

-  翻訳処理のエントリポイントです。
-  コマンドライン引数を解析し、`Translator` クラスの `translate()` メソッドを呼び出します。
-  複数ファイル、複数言語への翻訳に対応しています。

### **3.2. `ailingo/file_manager.py - generate_path_by_pattern()`**

-  出力ファイルパスを生成します。
-  `output_pattern` には、`Pathlib` で使用できる変数を指定できます。
-  `target` や `source` などの追加のコンテキスト変数を指定できます。

### **3.3. `ailingo/translator.py - translate()`**

-  ファイルの読み込み、翻訳、保存を行います。
-  `dryrun` オプションが指定されている場合は、実際にはファイルの変更を行いません。
-  `overwrite` オプションが指定されていない場合は、ファイルが存在する場合に上書き確認を行います。

### **3.4. `ailingo/translator.py - _translate_text()`**

-  LLMを使用してテキストの翻訳を行います。
-  ファイルパス、言語、追加のリクエストなどの情報をプロンプトに追加することで、翻訳の精度向上を目指します。

## **4. 今後の展望**

-  翻訳の品質向上のためのプロンプトエンジニアリング
-  翻訳以外のタスクへの対応
-  GUIアプリケーション化
-  プラグイン機構による拡張性向上
