package keystore

import "strings"

type Store struct {
	Tool    Tool
	Dialect Dialect
}

func (store Store) Save(owner Owner, secret string) error {
	return store.kept(owner.Account(), Secret{Value: secret})
}

func (store Store) Read(owner Owner) (string, error) {
	return store.found(store.Tool.Run(store.Dialect.Read(owner.Account())))
}

func (store Store) Delete(owner Owner) error {
	return store.removed(store.Tool.Run(store.Dialect.Delete(owner.Account())))
}

func (store Store) kept(account string, secret Secret) error {
	if !secret.Storable() {
		return Failures{}.WrongForm()
	}
	return store.succeeded(store.Tool.Run(store.Dialect.Save(account, secret.Value)))
}

func (Store) succeeded(result Result, err error) error {
	if err == nil && result.Code != 0 {
		return Failures{}.Unusable()
	}
	return err
}

func (store Store) removed(result Result, err error) error {
	if err == nil && store.Dialect.Missing(result) {
		return nil
	}
	return store.succeeded(result, err)
}

func (store Store) found(result Result, err error) (string, error) {
	switch {
	case err != nil:
		return "", err
	case store.Dialect.Missing(result):
		return "", Failures{}.NotSignedIn()
	case result.Code != 0:
		return "", Failures{}.Unusable()
	}
	return store.checked(Secret{Value: strings.TrimSuffix(result.Output, "\n")})
}

func (Store) checked(secret Secret) (string, error) {
	if !secret.Storable() {
		return "", Failures{}.WrongForm()
	}
	return secret.Value, nil
}
