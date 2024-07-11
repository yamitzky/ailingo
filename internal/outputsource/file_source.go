package outputsource

import (
	"os"
	"path/filepath"
	"strings"
)

type FileOutputSource struct {
	path string
}

func NewFileOutputSource(path string) *FileOutputSource {
	return &FileOutputSource{
		path: path,
	}
}

func NewFileOutputSourceFromPattern(inputPath, pattern, sourceLanguage, targetLanguage string) *FileOutputSource {
	dir := filepath.Dir(inputPath)
	stem := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	ext := filepath.Ext(inputPath)

	outputPath := pattern
	outputPath = strings.ReplaceAll(outputPath, "{parent}", dir)
	outputPath = strings.ReplaceAll(outputPath, "{stem}", stem)
	outputPath = strings.ReplaceAll(outputPath, "{suffix}", ext)
	outputPath = strings.ReplaceAll(outputPath, "{source}", sourceLanguage)
	outputPath = strings.ReplaceAll(outputPath, "{target}", targetLanguage)

	return NewFileOutputSource(outputPath)
}

func NewFileOutputSourceFromReplacement(inputPath, sourceLanguage, targetLanguage string) *FileOutputSource {
	outputPath := strings.ReplaceAll(inputPath, sourceLanguage, targetLanguage)
	return NewFileOutputSource(outputPath)
}

func (f *FileOutputSource) Write(text string) error {
	return os.WriteFile(f.path, []byte(text), 0644)
}

func (f *FileOutputSource) Read() (string, error) {
	content, err := os.ReadFile(f.path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func (f *FileOutputSource) Exists() bool {
	_, err := os.Stat(f.path)
	return err == nil
}

func (f *FileOutputSource) Path() string {
	return f.path
}
