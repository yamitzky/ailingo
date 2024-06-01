from typing import TypeVar
import os

import instructor
from pydantic import BaseModel
from typing import Iterable, Any
from openai.types.chat import ChatCompletionMessageParam


T = TypeVar("T", bound=BaseModel | Iterable[Any])


class LLM:
    model_name: str
    client: instructor.Instructor | None
    _model_set: bool

    def __init__(self, model_name: str) -> None:
        self.model_name = model_name
        self._model_set = False
        self.client = None

        if model_name.startswith("gpt"):
            from openai import OpenAI

            self.client = instructor.from_openai(OpenAI())
        elif model_name.startswith("claude"):
            from anthropic import Anthropic

            self.client = instructor.from_anthropic(Anthropic())
        elif model_name.startswith("gemini"):
            import google.generativeai as genai

            genai.configure(api_key=os.getenv("GEMINI_API_KEY"))
            self._model_set = True
            self.client = instructor.from_gemini(
                genai.GenerativeModel(model_name=model_name)
            )
            print("this is gemini")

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

        if not self.client:
            # When using litellm, do not use instructor
            from litellm import completion

            response = completion(model=self.model_name, messages=messages)
            return response["choices"][0]["message"]["content"]  # type: ignore

        elif self._model_set:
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
