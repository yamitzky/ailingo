## 全体の実装方針の概要

- `-e` または `--edit` オプションを追加し、指定された場合はエディターモードで動作するようにする。
- エディターモードでは、`typer` の代わりに、` tempfile` と `subprocess` を使用してエディターを起動し、入力を取得する。
- エディターモード以外では、`typer` を使用してコマンドライン引数を解析する。
- その他のオプションは、エディターモードと通常モードの両方で同様に機能するように実装する。

## 必要な外部ライブラリ

- `tempfile`: 一時ファイルの作成
- `subprocess`: 外部コマンドの実行

## 各ファイルごとの変更内容

### `ailingo/cli.py`

- 変更
- エディターモードの処理を追加
- エディターモードの場合、`typer.Typer().command()` デコレータを使わずに、直接関数を呼び出す
- `translate()` 関数を呼び出す際に、エディターモードの場合は標準出力に出力する

### `ailingo/translator.py`

- 変更
- `translate()` 関数の返り値にファイルパスを追加する

## 実装概要

```python
# ailingo/cli.py

import tempfile
import subprocess
from typing import Optional
import typer
from .translator import Translator

app = typer.Typer()


@app.command()
def translate(
    file_paths: list[str] = typer.Argument(..., help="File paths to be translated."),
    source_language: Optional[str] = typer.Option(None, "--source", "-s", help="Source language code."),
    target_languages_str: str = typer.Option(
        "ja", "--target", "-t", help="Comma-separated target language codes."
    ),
    model_name: str = typer.Option("gpt-4", "--model", "-m", help="Generative AI model name."),
    output_pattern: str = typer.Option(
        "{parent}/{stem}.{target}{suffix}", "--output", "-o", help="Output file name pattern."
    ),
    overwrite: bool = typer.Option(False, "-y", help="Overwrite without confirmation."),
    request: Optional[str] = typer.Option(None, "--request", "-r", help="Translation request."),
    dryrun: bool = typer.Option(False, "--dryrun", help="Dry run."),
    quiet: bool = typer.Option(False, "--quiet", help="Suppress output messages."),
    edit: bool = typer.Option(False, "-e", "--edit", help="Edit mode."),
):
    """
    Translate given file(s) into specified language(s) using a generative AI model.
    """
    if edit:
        with tempfile.NamedTemporaryFile(mode="w+", suffix=".txt", delete=False) as f:
            try:
                subprocess.run([editor, f.name], check=True)
            except FileNotFoundError:
                print(f"Editor '{editor}' not found. Please set a default editor.")
                raise typer.Exit(code=1)
            file_path = f.name
    else:
        file_path = ...
    translator = Translator(
        source_language=source_language,
        target_languages_str=target_languages_str,
        model_name=model_name,
        output_pattern=output_pattern,
        overwrite=overwrite,
        request=request,
        dryrun=dryrun,
        quiet=quiet,
    )
    if edit:
        translated_text = translator.translate(file_path=file_path)
        print(translated_text, end="")
    else:
        translator.translate(file_path=file_path)


# ailingo/translator.py

    def translate(
        self,
        file_path: str,
    ) -> str:
        """
        Translates a single file and saves the result.
        """
        return ...

```
