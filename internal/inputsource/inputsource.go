package inputsource

type InputSource interface {
	Read() (string, error)
	Path() string
}
