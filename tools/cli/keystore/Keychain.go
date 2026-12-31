package keystore

type Keychain struct{}

func (Keychain) Name() string {
	return "security"
}

func (Keychain) Save(account string, secret string) Step {
	line := "add-generic-password -U -s " + Product{}.Name() + " -a " + account + " -w " + secret + "\n"
	return Step{Arguments: []string{"-i"}, Input: line}
}

func (keychain Keychain) Read(account string) Step {
	return Step{Arguments: append(keychain.item("find-generic-password", account), "-w")}
}

func (keychain Keychain) Delete(account string) Step {
	return Step{Arguments: keychain.item("delete-generic-password", account)}
}

func (Keychain) Missing(result Result) bool {
	const itemNotFound = 44
	return result.Code == itemNotFound
}

func (keychain Keychain) item(action string, account string) []string {
	return []string{action, "-s", Product{}.Name(), "-a", account}
}
