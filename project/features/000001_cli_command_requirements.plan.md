## ailingo CLI ツール 実装計画 (詳細版)

### 全体の実装方針の概要

本実装計画では、前述のコード設計とインターフェース定義に基づき、ailingo CLI ツールを実装する。各モジュール/クラス/関数の責務を明確に分離し、可読性・保守性の高いコードを目指す。また、pytest を用いた網羅的なユニットテストを実施し、品質の担保にも努める。

### 必要な外部ライブラリ

- typer: コマンドラインインターフェース構築
- litellm: 生成AIモデルとの連携
- pathlib: ファイルパス操作

### 各ファイルごとの変更内容

#### `ailingo/cli.py`

- 作成する
- `typer` を用いてコマンドラインインターフェースを定義する
- サブコマンド `translate` を定義し、ファイルパス、翻訳先言語、AIモデル名、出力パターン、上書き確認オプションを受け取れるようにする
- 各オプションに適切な型アノテーション、ヘルプメッセージを追加する
- `Translator` クラスのインスタンスを作成し、翻訳処理を実行する

#### `ailingo/core/translator.py`

- 作成する
- `Translator` クラスを定義する
- `ApiClient` と `FileManager` を利用して、翻訳処理の全体の流れを制御する
- ファイルを読み込み、翻訳を実行し、結果を保存する
- 進捗表示、ログ出力などを担当する

#### `ailingo/core/file_manager.py`

- 作成する
- `FileManager` クラスを定義する
- ファイルの読み込み、保存、出力ファイルパス生成などのファイル操作を担う
- `pathlib` を用いてファイルパスを扱う

#### `ailingo/core/api_client.py`

- 作成する
- `ApiClient` クラスを定義する
- `litellm` ライブラリを用いて、選択されたAIモデルに翻訳リクエストを送信する

#### `ailingo/models.py`

- 作成する
- `TranslationRequest` データクラスを定義する
- 翻訳リクエストのパラメータ (テキスト、言語など) を保持する

#### `ailingo/utils.py`

- 作成する
- ロガーの設定など、共通で使用するユーティリティ関数を定義する

#### `tests/test_cli.py`

- 作成する
- `ailingo/cli.py` のテストを実装する

#### `tests/test_translator.py`

- 作成する
- `ailingo/core/translator.py` のテストを実装する

#### `tests/test_file_manager.py`

- 作成する
- `ailingo/core/file_manager.py` のテストを実装する

#### `tests/test_api_client.py`

- 作成する
- `ailingo/core/api_client.py` のテストを実装する

#### `tests/test_models.py`

- 作成する
- `ailingo/models.py` のテストを実装する

#### `tests/test_utils.py`

- 作成する
- `ailingo/utils.py` のテストを実装する

#### `ailingo/__init__.py`, `tests/__init__.py`

- 作成する
- 空ファイルを作成

### 実装概要

```python
# ailingo/cli.py
import typer
from typing import List
from .core import Translator

app = typer.Typer()

@app.command()
def translate(
    file_paths: List[str] = typer.Argument(..., help="翻訳対象のファイルパス"),
    target_languages: str = typer.Option(..., "-t", "--target", help="カンマ区切りで指定する翻訳先の言語"),
    model_name: str = typer.Option(None, "-m", "--model", envvar="MODEL_NAME", help="使用するAIモデル名"),
    output_pattern: str = typer.Option(None, "-o", "--output", help="出力ファイル名のパターン"),
    overwrite: bool = typer.Option(False, "-y", "--yes", help="上書き確認をスキップ"),
) -> None:
    """
    指定されたファイルを翻訳します。
    """
    # ...

if __name__ == "__main__":
    app()

# ailingo/core/translator.py
from typing import List
from .api_client import ApiClient
from .file_manager import FileManager
from .models import TranslationRequest
from .utils import setup_logger

logger = setup_logger(__name__)

class Translator:
    def __init__(self, api_client: ApiClient, file_manager: FileManager) -> None:
        # ...

    def translate(self, file_paths: List[str], target_languages: List[str], output_pattern: str, overwrite: bool) -> None:
        """
        指定されたファイルを読み込み、翻訳を実行し、結果を保存します。
        """
        # ...

# ailingo/core/file_manager.py
from pathlib import Path
from typing import Dict

class FileManager:
    def read_text_file(self, file_path: str) -> str:
        """
        指定されたパスからテキストファイルを読み込みます。
        """
        # ...

    def save_text_file(self, file_path: str, content: str, overwrite: bool) -> None:
        """
        指定されたパスにテキストファイルを保存します。
        """
        # ...

    def generate_output_path(self, input_path: str, target_language: str, output_pattern: str) -> str:
        """
        入力ファイルパスとパターンから出力ファイルパスを生成します。
        """
        # ...

# ailingo/core/api_client.py
import os
from litellm import completion

class ApiClient:
    def __init__(self, model_name: str) -> None:
        # ...

    def translate_text(self, text: str, target_language: str) -> str:
        """
        指定されたテキストを、指定された言語に翻訳します。
        """
        # ...

# ailingo/models.py
from dataclasses import dataclass

@dataclass
class TranslationRequest:
    text: str
    target_language: str

# ailingo/utils.py
import logging

def setup_logger(name: str) -> logging.Logger:
    """
    ロガーを設定します。
    """
    # ...


# tests/test_cli.py
from typer.testing import CliRunner
from ailingo.cli import app

runner = CliRunner()

def test_translate_command():
    """
    translate コマンドのテスト
    正常系: 必要な引数が指定されている場合、翻訳処理が実行される
    異常系: ファイルパスが指定されていない場合、エラーとなる
    異常系: 翻訳先言語が指定されていない場合、エラーとなる
    """
    # ...

# tests/test_translator.py
from unittest.mock import MagicMock
from ailingo.core.translator import Translator

def test_translate():
    """
    Translator.translate() のテスト
    正常系: ファイルの読み込み、翻訳、保存が正しく行われる
    異常系: ファイルが存在しない場合、エラー処理が行われる
    """
    # ...

# tests/test_file_manager.py
import os
from ailingo.core.file_manager import FileManager

def test_read_text_file():
    """
    FileManager.read_text_file() のテスト
    正常系: ファイルが存在する場合、内容が文字列として取得できる
    異常系: ファイルが存在しない場合、エラー処理が行われる
    """
    # ...

def test_save_text_file():
    """
    FileManager.save_text_file() のテスト
    正常系: ファイルが正しく保存される
    正常系: 上書き確認が正しく行われる
    """
    # ...

def test_generate_output_path():
    """
    FileManager.generate_output_path() のテスト
    正常系: 出力ファイルパスが正しく生成される
    """
    # ...

# tests/test_api_client.py
from unittest.mock import patch
from ailingo.core.api_client import ApiClient

@patch("ailingo.core.api_client.completion")
def test_translate_text(mock_completion):
    """
    ApiClient.translate_text() のテスト
    正常系: API リクエストが送信され、翻訳結果が返される
    異常系: API エラーが発生した場合、エラー処理が行われる
    """
    # ...

# tests/test_models.py
from ailingo.models import TranslationRequest

def test_translation_request():
    """
    TranslationRequest のテスト
    正常系: 属性が正しく設定されている
    """
    # ...

# tests/test_utils.py
import logging
from ailingo.utils import setup_logger

def test_setup_logger():
    """
    setup_logger() のテスト
    正常系: ロガーが正しく設定されている
    """
    # ...
```
