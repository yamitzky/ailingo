from typing import Annotated

from pydantic import AfterValidator, Field, ValidationError


def _validate_result(value: str):
    value = value.strip()
    if value.startswith("```") and value.endswith("```"):
        raise ValidationError("Do not surround the translated text with ```.")
    return value


ResultText = Annotated[
    str,
    Field(
        description="The result text. Not surrounded by ```. Do not output any related comments."
    ),
    AfterValidator(_validate_result),
]
