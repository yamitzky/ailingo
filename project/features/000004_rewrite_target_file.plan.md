実装方針の概要
ailingoコマンドにおいて、--targetオプションが指定されなかった場合に、翻訳後のテキストで元のファイルを上書き保存する機能を追加します。この機能には、上書き保存前の確認ダイアログ表示と、-yオプションが指定されている場合の自動上書き保存も含まれます。

必要な外部ライブラリ
特になし（既存のライブラリを使用）
各ファイルごとの変更内容
ailingo/cli.py
変更
translate関数において、--targetオプションが指定されなかった場合の処理を追加。
上書き保存前の確認ダイアログ表示のロジックを追加。
ailingo/translator.py
変更
translateメソッドに、target_languageが指定されなかった場合の処理を追加。
上書き保存前の確認ダイアログ表示と自動上書き保存のロジックを追加。
実装概要

```python
# ailingo/cli.py

@app.command()
def translate(
    file_paths: List[str] = typer.Argument(..., help="Input file(s) to translate."),
    source_language: str = typer.Option(
        None, "-s", "--source", help="Source language(Optional)"
    ),
    target_languages_str: str = typer.Option(
        None, "-t", "--target", help="Comma-separated list of target languages. If omitted, original file will be overwritten."
    ),
    model_name: str = typer.Option(
        "gpt-4o",
        "-m",
        "--model",
        envvar="MODEL_NAME",
        help="Generative AI model to use for translation(e.g. gpt-4o, gemini-1.5-pro).",
    ),
    output_pattern: str = typer.Option(
        None,
        "-o",
        "--output",
        help="Output file name pattern.",
        show_default=DEFAULT_OUTPUT_PATTERN,
    ),
    overwrite: bool = typer.Option(
        False, "-y", "--yes", help="Skip confirmation before overwriting."
    ),
    request: str = typer.Option(
        None,
        "-r",
        "--request",
        help="Add a translation request",
    ),
    dryrun: bool = typer.Option(
        False, "--dry-run", help="Perform a trial run with no changes made."
    ),
) -> None:
    target_languages: List[str] = target_languages_str.split(",") if target_languages_str else []

    translator = Translator(model_name=model_name)
    for file_path in file_paths:
        if target_languages:
            for target_language in target_languages:
                translator.translate(
                    file_path=file_path,
                    source_language=source_language,
                    target_language=target_language,
                    output_pattern=output_pattern,
                    overwrite=overwrite,
                    dryrun=dryrun,
                    request=request,
                )
        else:
            translator.translate(
                file_path=file_path,
                source_language=source_language,
                target_language=None,
                output_pattern=None,
                overwrite=overwrite,
                dryrun=dryrun,
                request=request,
            )

# ailingo/translator.py

class Translator:
    def __init__(
        self,
        model_name: str,
        file_manager: FileManager | None = None,
        llm: LLM | None = None,
    ) -> None:
        self.file_manager = file_manager or FileManager()
        self.llm = llm or LLM(model_name)

    def translate(
        self,
        file_path: str,
        target_language: str | None,
        output_pattern: str | None,
        source_language: str | None = None,
        overwrite: bool = False,
        dryrun: bool = False,
        request: str | None = None,
    ) -> None:
        if not target_language:
            target_language = self._handle_overwrite(file_path, overwrite)

        output_path = self._generate_output_path(
            file_path=file_path,
            target_language=target_language,
            output_pattern=output_pattern,
            source_language=source_language,
        )

        if dryrun:
            logger.info(
                f"Translating {file_path} to {target_language} and saving to {output_path}."
            )
            return

        current_content: str | None = None
        if self.file_manager.check_exists(output_path):
            if not overwrite:
                overwrite = typer.confirm(
                    f"{output_path} already exists. Do you want to overwrite?",
                    default=True,
                )
                if not overwrite:
                    logger.info(f"Skipping saving to {output_path}.")
                    return
            current_content = self.file_manager.read_text_file(output_path)

        content = self.file_manager.read_text_file(file_path)
        translated_text = self._translate_text(
            text=content,
            current_text=current_content,
            file_path=file_path,
            source_language=source_language,
            target_language=target_language,
            request=request,
        )
        self.file_manager.save_text_file(output_path, translated_text)

    def _handle_overwrite(self, file_path: str, overwrite: bool) -> str:
        if not overwrite:
            overwrite = typer.confirm(
                f"{file_path} will be overwritten. Do you want to proceed?",
                default=True,
            )
            if not overwrite:
                raise typer.Abort()
        return Path(file_path).stem.split(".")[-1]
```
