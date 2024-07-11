package inputsource

import (
	"io/ioutil"
	"os"
	"os/exec"
)

type EditorInputSource struct {
	path string
}

func NewEditorInputSource() *EditorInputSource {
	return &EditorInputSource{
		path: "(temporary file)",
	}
}

func (e *EditorInputSource) Read() (string, error) {
	tempFile, err := ioutil.TempFile("", "ailingo-*.txt")
	if err != nil {
		return "", err
	}
	defer os.Remove(tempFile.Name())

	err = runEditor(tempFile.Name())
	if err != nil {
		return "", err
	}

	content, err := ioutil.ReadFile(tempFile.Name())
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func (e *EditorInputSource) Path() string {
	return e.path
}

func runEditor(filePath string) error {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vim"
	}

	cmd := exec.Command(editor, filePath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
