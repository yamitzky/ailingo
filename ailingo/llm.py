import os
from logging import getLogger
from typing import Any, Iterable, TypeVar

import instructor
from openai.types.chat import ChatCompletionMessageParam
from pydantic import BaseModel

T = TypeVar("T", bound=BaseModel | Iterable[Any])
logger = getLogger(__name__)


class LLM:
    model_name: str
    client: instructor.Instructor
    _model_set: bool

    def __init__(self, model_name: str) -> None:
        self.model_name = model_name
        self._model_set = False

        if model_name.startswith("gpt"):
            from openai import OpenAI

            logger.debug("Using OpenAI")
            self.client = instructor.from_openai(OpenAI())
        elif model_name.startswith("claude"):
            from anthropic import Anthropic

            logger.debug("Using Anthropic")
            self.client = instructor.from_anthropic(Anthropic())
        elif model_name.startswith("gemini"):
            import google.generativeai as genai

            logger.debug("Using Gemini")
            genai.configure(api_key=os.getenv("GEMINI_API_KEY"))
            self._model_set = True
            self.client = instructor.from_gemini(
                genai.GenerativeModel(model_name=model_name),
                mode=instructor.Mode.GEMINI_JSON,
            )
        else:
            from litellm import completion

            logger.debug("Using litellm")
            self.client = instructor.from_litellm(
                completion, mode=instructor.Mode.MD_JSON
            )

    def completion(
        self,
        prompt: list[ChatCompletionMessageParam] | str,
        response_model: type[T] = str,
    ) -> T:
        if isinstance(prompt, str):
            messages: list[ChatCompletionMessageParam] = [
                {"content": prompt, "role": "user"}
            ]
        else:
            messages = prompt

        if self._model_set:
            # Gemini has a different API, do not pass model
            return self.client.messages.create(
                messages=messages,
                response_model=response_model,
            )
        else:
            return self.client.messages.create(
                model=self.model_name,
                messages=messages,
                response_model=response_model,
            )
