package contracts

type consumer struct {
	Consumer           string
	Contract           string
	Pointer            string
	Fields             map[string]string
	Fixture            any
	ForbidPersonalData bool
}

type M = map[string]any
