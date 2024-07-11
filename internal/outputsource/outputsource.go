package outputsource

type OutputSource interface {
	Write(text string) error
	Read() (string, error)
	Exists() bool
	Path() string
}
