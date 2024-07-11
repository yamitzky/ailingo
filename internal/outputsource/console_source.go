package outputsource

import (
	"fmt"
)

type ConsoleOutputSource struct {
	path           string
	preferMarkdown bool
}

func NewConsoleOutputSource(preferMarkdown bool) *ConsoleOutputSource {
	return &ConsoleOutputSource{
		path:           "(console)",
		preferMarkdown: preferMarkdown,
	}
}

func (c *ConsoleOutputSource) Write(text string) error {
	_, err := fmt.Println(text)
	return err
}

func (c *ConsoleOutputSource) Read() (string, error) {
	return "", fmt.Errorf("reading from console is not supported")
}

func (c *ConsoleOutputSource) Exists() bool {
	return false
}

func (c *ConsoleOutputSource) Path() string {
	return c.path
}
