## 全体の実装方針の概要

GitHub Actions を用いた CI/CD パイプラインを構築する。
push 時と pull request 作成時に、コードチェック、テストを実行する。
テスト実行時には、カバレッジレポートを生成する。
poetry を使用してビルドを行う。
デプロイは任意とし、設定する場合はタグの push をトリガーとする。

## 必要な外部ライブラリ

- pytest
- pytest-cov

## 各ファイルごとの変更内容

### .github/workflows/ci.yml

- 作成するのか、変更するのか、削除するのか、変更を明確にする : 新規作成
- 以下、箇条書きで変更内容をなるべく詳細に記載する
    - push 時と pull request 作成時に実行されるワークフローを定義する
    - コードチェックジョブを定義する
        - ruff を使用して、コードスタイルのチェックと自動修正を行う
        - pyright を使用して、静的型チェックを行う
    - テストジョブを定義する
        - pytest を使用して、ユニットテストを実行する
        - pytest-cov を使用して、カバレッジレポートを生成する
    - ビルドジョブを定義する
        - poetry を使用して、アプリケーションのパッケージを作成する
    - デプロイジョブを定義する
        - タグの push をトリガーとする
        - PyPI など、適切なパッケージリポジトリへの自動デプロイを設定する

## 実装概要

```python
# .github/workflows/ci.yml

# GitHub Actions ワークフローの定義
# ...

# コードチェックジョブ
# ...

# テストジョブ
# ...

# ビルドジョブ
# ...

# デプロイジョブ
# ...

```

```python
# ailingo/translator.py

def translate_text(text: str, source_language: str, target_language: str, model_name: str) -> str:
    """
    テキストを翻訳する。
    """
    # ...
```

```python
# tests/test_translator.py

def test_translate_text():
    """
    translate_text 関数のテスト
    """
    # ...
```
