package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v2"
	"github.com/yamitzky/ailingo/internal/inputsource"
	"github.com/yamitzky/ailingo/internal/outputsource"
	"github.com/yamitzky/ailingo/internal/translator"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const (
	defaultOutputPattern = "{parent}/{stem}.{target}{suffix}"
)

type InputMode string

const (
	InputModeEdit InputMode = "edit"
	InputModeURL  InputMode = "url"
	InputModeFile InputMode = "file"
)

type AilingoFlags struct {
	FilePaths       []string
	URL             string
	SourceLanguage  string
	TargetLanguages cli.StringSlice
	ModelName       string
	OutputPattern   string
	Override        bool
	Request         string
	Edit            bool
	DryRun          bool
	Quiet           bool
	Debug           bool
	Stream          bool
}

func main() {
	flags := &AilingoFlags{}

	app := &cli.App{
		Name:            "ailingo",
		Usage:           "AILingo is a translation tool using AI models",
		HideHelpCommand: true,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "url",
				Aliases:     []string{"u"},
				Usage:       "URL to translate",
				Destination: &flags.URL,
			},
			&cli.StringFlag{
				Name:        "source",
				Aliases:     []string{"s"},
				Usage:       "Source language (Optional)",
				Destination: &flags.SourceLanguage,
			},
			&cli.StringSliceFlag{
				Name:        "target",
				Aliases:     []string{"t"},
				Usage:       "Comma-separated list of target languages. If omitted, original file will be rewritten",
				Destination: &flags.TargetLanguages,
			},
			&cli.StringFlag{
				Name:        "model",
				Aliases:     []string{"m"},
				Value:       "gpt-4o",
				Usage:       "Generative AI model to use for translation (e.g. gpt-4o, gemini-1.5-pro)",
				EnvVars:     []string{"AILINGO_MODEL"},
				Destination: &flags.ModelName,
			},
			&cli.StringFlag{
				Name:        "output",
				Aliases:     []string{"o"},
				Usage:       "Output file name pattern",
				Destination: &flags.OutputPattern,
			},
			&cli.BoolFlag{
				Name:        "yes",
				Aliases:     []string{"y"},
				Usage:       "Skip confirmation before overwriting",
				Destination: &flags.Override,
			},
			&cli.StringFlag{
				Name:        "request",
				Aliases:     []string{"r"},
				Usage:       "Add a translation request",
				Destination: &flags.Request,
			},
			&cli.BoolFlag{
				Name:        "edit",
				Aliases:     []string{"e"},
				Usage:       "Edit mode",
				Destination: &flags.Edit,
			},
			&cli.BoolFlag{
				Name:        "dry-run",
				Usage:       "Perform a trial run with no changes made",
				Destination: &flags.DryRun,
			},
			&cli.BoolFlag{
				Name:        "quiet",
				Aliases:     []string{"q"},
				Usage:       "Suppress all output messages",
				Destination: &flags.Quiet,
			},
			&cli.BoolFlag{
				Name:        "debug",
				Usage:       "Enable debug mode",
				Destination: &flags.Debug,
			},
			&cli.BoolFlag{
				Name:        "stream",
				Usage:       "Enable/disable streaming output. Default is not streaming. (Experimental)",
				Destination: &flags.Stream,
			},
		},
		Action: func(c *cli.Context) error {
			err := validate(flags)
			if err != nil {
				return err
			}

			flags.FilePaths = c.Args().Slice()

			return runTranslate(flags)
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}
}

func runTranslate(flags *AilingoFlags) error {
	if flags.Debug {
		log.Println("Debug mode enabled.")
	}
	if flags.DryRun {
		log.Println("Dry run enabled.")
	}

	inputMode := getInputMode(flags)
	log.Printf("%s mode enabled.", cases.Title(language.English).String(string(inputMode)))

	inputSources := getInputSources(flags, inputMode)

	if inputMode == "url" && flags.Request == "" {
		flags.Request = "Original text is extracted from a website. Convert it to markdown."
	}

	translator, err := translator.NewTranslator(flags.ModelName)
	if err != nil {
		return fmt.Errorf("error creating translator: %v", err)
	}

	targetLanguages := flags.TargetLanguages.Value()
	if len(targetLanguages) == 0 {
		targetLanguages = []string{""}
	}

	for _, inputSource := range inputSources {
		for _, targetLanguage := range targetLanguages {
			outputSource := getOutputSource(flags, inputMode, inputSource, targetLanguage)

			err := translator.Translate(
				inputSource,
				outputSource,
				flags.SourceLanguage,
				targetLanguage,
				flags.Override,
				flags.DryRun,
				flags.Request,
				flags.Quiet,
				flags.Stream,
			)
			if err != nil {
				return fmt.Errorf("error during translation: %v", err)
			}
		}
	}

	return nil
}

func validate(flags *AilingoFlags) error {
	targetLanguages := flags.TargetLanguages.Value()

	if flags.Edit && len(flags.FilePaths) > 0 {
		return fmt.Errorf("file paths cannot be specified in edit mode")
	}
	if flags.Edit && len(targetLanguages) > 1 {
		return fmt.Errorf("multiple target languages cannot be specified in edit mode")
	}
	if flags.Edit && flags.URL != "" {
		return fmt.Errorf("cannot specify both url and edit")
	}
	if flags.URL != "" && len(targetLanguages) > 1 {
		return fmt.Errorf("multiple target languages cannot be specified with url")
	}
	if len(flags.FilePaths) > 0 && flags.URL != "" {
		return fmt.Errorf("cannot specify both file_paths and url")
	}
	if len(flags.FilePaths) == 0 && flags.URL == "" && !flags.Edit {
		return fmt.Errorf("no input source specified")
	}
	return nil
}

func getInputMode(flags *AilingoFlags) InputMode {
	if flags.Edit {
		return InputModeEdit
	}
	if flags.URL != "" {
		return InputModeURL
	}
	return InputModeFile
}

func getInputSources(flags *AilingoFlags, inputMode InputMode) []inputsource.InputSource {
	switch inputMode {
	case InputModeEdit:
		return []inputsource.InputSource{inputsource.NewEditorInputSource()}
	case InputModeURL:
		return []inputsource.InputSource{inputsource.NewUrlInputSource(flags.URL, flags.Quiet)}
	default:
		var sources []inputsource.InputSource
		for _, path := range flags.FilePaths {
			sources = append(sources, inputsource.NewFileInputSource(path))
		}
		return sources
	}
}

func getOutputSource(flags *AilingoFlags, inputMode InputMode, inputSource inputsource.InputSource, targetLanguage string) outputsource.OutputSource {
	preferMarkdown := inputMode == "url" || filepath.Ext(inputSource.Path()) == ".md"

	if flags.OutputPattern == "-" {
		return outputsource.NewConsoleOutputSource(preferMarkdown)
	}

	if flags.OutputPattern != "" {
		return outputsource.NewFileOutputSourceFromPattern(inputSource.Path(), flags.OutputPattern, flags.SourceLanguage, targetLanguage)
	}

	if inputMode == "url" || inputMode == "edit" {
		return outputsource.NewConsoleOutputSource(preferMarkdown)
	}

	if flags.SourceLanguage != "" && targetLanguage != "" {
		return outputsource.NewFileOutputSourceFromReplacement(inputSource.Path(), flags.SourceLanguage, targetLanguage)
	}

	if targetLanguage != "" {
		return outputsource.NewFileOutputSourceFromPattern(inputSource.Path(), defaultOutputPattern, "", targetLanguage)
	}

	return outputsource.NewFileOutputSource(inputSource.Path())
}
