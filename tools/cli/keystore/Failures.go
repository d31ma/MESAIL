package keystore

import "mesail.dev/tools/cli/command"

type Failures struct{}

func (failures Failures) NoStore() command.Failure {
	return failures.unexpected("no key store was found, so the session cannot be kept")
}

func (failures Failures) Unusable() command.Failure {
	return failures.unexpected("the key store cannot be used")
}

func (failures Failures) WrongForm() command.Failure {
	return failures.unexpected("the session key has a form that cannot be kept")
}

func (Failures) NotSignedIn() command.Failure {
	return command.ExitCodes{}.NotSignedIn().Failure("not signed in")
}

func (Failures) unexpected(message string) command.Failure {
	return command.ExitCodes{}.Unexpected().Failure(message)
}
