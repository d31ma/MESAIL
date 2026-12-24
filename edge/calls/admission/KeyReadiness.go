package admission

type KeyReadiness interface {
	Readable() error
}
