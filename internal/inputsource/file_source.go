package inputsource

import (
	"os"
)

type FileInputSource struct {
	path string
}

func NewFileInputSource(path string) *FileInputSource {
	return &FileInputSource{
		path: path,
	}
}

func (f *FileInputSource) Read() (string, error) {
	content, err := os.ReadFile(f.path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func (f *FileInputSource) Path() string {
	return f.path
}
