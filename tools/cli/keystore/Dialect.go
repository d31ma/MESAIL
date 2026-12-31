package keystore

type Dialect interface {
	Name() string
	Save(account string, secret string) Step
	Read(account string) Step
	Delete(account string) Step
	Missing(result Result) bool
}
