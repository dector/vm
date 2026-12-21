package fake

type Backend struct {
	BackendName string
}

func (b Backend) Name() string {
	return b.BackendName
}

func (Backend) Available() bool {
	return true
}
