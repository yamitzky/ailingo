package translator

import (
	"context"
	"fmt"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/yamitzky/ailingo/internal/inputsource"
	"github.com/yamitzky/ailingo/internal/outputsource"
	"github.com/yamitzky/ailingo/internal/prompt"
)

type LLM struct {
	model     *llms.Model
	modelName string
}

func NewLLMModel(modelName string) (llms.Model, error) {
	return openai.New()
}

type Translator struct {
	llm           llms.Model
	promptBuilder *prompt.PromptBuilder
}

func NewTranslator(modelName string) (*Translator, error) {
	llm, err := NewLLMModel(modelName)
	if err != nil {
		return nil, err
	}

	promptBuilder, err := prompt.NewPromptBuilder()
	if err != nil {
		return nil, err
	}

	return &Translator{
		llm:           llm,
		promptBuilder: promptBuilder,
	}, nil
}

func (t *Translator) Translate(
	inputSource inputsource.InputSource,
	outputSource outputsource.OutputSource,
	sourceLanguage string,
	targetLanguage string,
	overwrite bool,
	dryrun bool,
	request string,
	quiet bool,
	stream bool,
) error {
	inputText, err := inputSource.Read()
	if err != nil {
		return fmt.Errorf("error reading input: %v", err)
	}

	var currentText string
	if outputSource.Exists() && !overwrite {
		currentText, err = outputSource.Read()
		if err != nil {
			return fmt.Errorf("error reading existing output: %v", err)
		}
	}

	prompt, err := t.buildPrompt(inputSource.Path(), inputText, sourceLanguage, targetLanguage, request, currentText)
	if err != nil {
		return fmt.Errorf("error building prompt: %v", err)
	}

	ctx := context.Background()
	translatedResp, err := t.llm.GenerateContent(ctx, prompt)
	if err != nil {
		return fmt.Errorf("error during translation: %v", err)
	}

	if !dryrun {
		err = outputSource.Write(translatedResp.Choices[0].Content)
		if err != nil {
			return fmt.Errorf("error writing output: %v", err)
		}
	}

	if !quiet {
		fmt.Printf("Translation completed for %s to %s\n", inputSource.Path(), outputSource.Path())
	}

	return nil
}

func (t *Translator) buildPrompt(inputPath, inputText, sourceLanguage, targetLanguage, request, currentText string) ([]llms.MessageContent, error) {
	promptData := &prompt.PromptData{
		InputPath:      inputPath,
		InputText:      inputText,
		SourceLanguage: sourceLanguage,
		TargetLanguage: targetLanguage,
		Request:        request,
		CurrentText:    currentText,
	}
	promptText, err := t.promptBuilder.Build(promptData)
	if err != nil {
		return nil, fmt.Errorf("error building prompt: %v", err)
	}

	return []llms.MessageContent{
		{
			Role: llms.ChatMessageTypeSystem,
			Parts: []llms.ContentPart{
				llms.TextContent{Text: promptText},
			},
		},
	}, nil
}
