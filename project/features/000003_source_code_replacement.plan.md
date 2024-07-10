## 全体の実装方針の概要

- `--source` オプションを追加し、翻訳元言語コードを受け取れるようにする。
- `FileConverter` クラスに翻訳先ファイル名を生成するメソッドを追加する。
- `translate` コマンドで `--source` オプションと `--output` オプションの値に従ってファイル名を生成するように処理を変更する。
- テストコードを追加し、`--source` オプションを使った場合のファイル名生成ロジックを検証する。

## 必要な外部ライブラリ

- 必要な外部ライブラリの変更なし

## 各ファイルごとの変更内容

### ailingo/file_manager.py

- 変更
    - `FileManager` クラスに `generate_output_filename` メソッドを追加する。
    - `generate_output_filename` メソッドは `--source` オプションと `--output` オプションの値に従ってファイル名を生成する。

### tests/test_file_manager.py

- 変更
    - `test_generate_output_filename` 関数を追加する。
    - `test_generate_output_filename` 関数で `--source` オプションを使った場合のファイル名生成ロジックを検証する。


## 実装概要

```python
# ailingo/file_manager.py

class FileConverter:
    # 省略
    def generate_output_filename(self, input_filepath: Path, target_lang: str) -> Path:
        """Generates the output filename based on the input filename and target language."""
        # --output option takes precedence
        if self.output_filepath:
            return self.output_filepath
        # If --source option is specified, insert the target language code before the extension
        if self.source_lang:
            return self.insert_language_code_before_extension(input_filepath, target_lang)
        # Otherwise, use the original filename with the target language code appended
        return self.append_language_code(input_filepath, target_lang)

# tests/test_file_manager.py

def test_generate_output_filename(file_converter):
    """Test the generate_output_filename method."""
    # Test cases for various filename patterns and language codes
    # ...
```
