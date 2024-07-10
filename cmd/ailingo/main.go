package main

import (
	"fmt"
	"log"
	"os"

	"github.com/urfave/cli/v2"
	"github.com/yourusername/ailingo/internal/translator"
)

func main() {
	app := &cli.App{
		Name:  "ailingo",
		Usage: "AI-powered translation and text processing tool",
		Commands: []*cli.Command{
			{
				Name:  "translate",
				Usage: "Translate input file(s)",
				Flags: []cli.Flag{
					&cli.StringSliceFlag{
						Name:    "file",
						Aliases: []string{"f"},
						Usage:   "Input file(s) to translate",
					},
					&cli.StringFlag{
						Name:    "url",
						Aliases: []string{"u"},
						Usage:   "URL to translate",
					},
					&cli.StringSliceFlag{
						Name:    "language",
						Aliases: []string{"l"},
						Usage:   "Target language(s) for translation",
					},
					&cli.BoolFlag{
						Name:    "edit",
						Aliases: []string{"e"},
						Usage:   "Edit input in default editor before translation",
					},
					// Add more flags as needed
				},
				Action: translateCommand,
			},
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}
}

func translateCommand(c *cli.Context) error {
	filePaths := c.StringSlice("file")
	url := c.String("url")
	targetLanguages := c.StringSlice("language")
	edit := c.Bool("edit")

	t := translator.New()

	// Validate inputs
	if err := t.Validate(edit, filePaths, targetLanguages, url); err != nil {
		return err
	}

	// Get input sources
	inputSources, err := t.GetInputSources(filePaths, url, edit)
	if err != nil {
		return err
	}

	// Get output sources
	outputSources, err := t.GetOutputSources(inputSources, targetLanguages)
	if err != nil {
		return err
	}

	// Perform translation
	if err := t.Translate(inputSources, outputSources); err != nil {
		return err
	}

	fmt.Println("Translation completed")
	return nil
}
