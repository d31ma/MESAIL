package keystore

type SecretService struct{}

func (SecretService) Name() string {
	return "secret-tool"
}

func (service SecretService) Save(account string, secret string) Step {
	return Step{Arguments: service.item(account, "store", "--label="+Product{}.Name()+" session"), Input: secret}
}

func (service SecretService) Read(account string) Step {
	return Step{Arguments: service.item(account, "lookup")}
}

func (service SecretService) Delete(account string) Step {
	return Step{Arguments: service.item(account, "clear")}
}

func (SecretService) Missing(result Result) bool {
	const nothingFound = 1
	return result.Code == nothingFound && !result.Complained
}

func (SecretService) item(account string, action ...string) []string {
	return append(action, "application", Product{}.Name(), "account", account)
}
