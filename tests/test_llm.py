import os
from unittest import mock

from ailingo.llm import LLM


def test_llm_init():
    llm = LLM(model_name="gpt-3.5-turbo")
    assert llm.model_name == "gpt-3.5-turbo"
    assert llm.client.provider.name == "OPENAI"


def test_llm_init_gemini():
    llm = LLM(model_name="gemini-pro")
    assert llm.model_name == "gemini-pro"
    assert llm.client.provider.name == "GEMINI"


def test_anthropic_init():
    llm = LLM(model_name="claude-3-haiku")
    assert llm.model_name == "claude-3-haiku"
    assert llm.client.provider.name == "ANTHROPIC"


def test_litellm_init():
    llm = LLM(model_name="lit-Mistral-7B-Instruct-v0.2")
    assert llm.model_name == "lit-Mistral-7B-Instruct-v0.2"
    # LiteLLM is a special case, it simulates OpenAI's API
    assert llm.client.provider.name == "OPENAI"


def test_llm_completion():
    with mock.patch("ailingo.llm.instructor") as mock_instructor:
        mock_client = mock.MagicMock()
        mock_client.messages.create.return_value = "test-response"
        mock_instructor.from_openai.return_value = mock_client
        llm = LLM(model_name="gpt-3.5-turbo")
        response = llm.completion(prompt="test-prompt")
        assert response == "test-response"


@mock.patch.dict(os.environ, {"GEMINI_API_KEY": "test-key"})
def test_llm_completion_gemini():
    with mock.patch("ailingo.llm.instructor") as mock_instructor:
        mock_client = mock.MagicMock()
        mock_client.messages.create.return_value = "test-response"
        mock_instructor.from_gemini.return_value = mock_client

        llm = LLM(model_name="gemini-pro")
        response = llm.completion(prompt="test-prompt")
        assert response == "test-response"
        mock_client.messages.create.assert_called_once_with(
            messages=[{"content": "test-prompt", "role": "user"}], response_model=str
        )
