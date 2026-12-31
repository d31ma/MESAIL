package command

type ExitCode struct {
	Number  int    `json:"number"`
	Code    string `json:"code"`
	Meaning string `json:"meaning"`
}

func (exit ExitCode) Failure(message string) Failure {
	return Failure{Code: exit.Code, Message: message, Exit: exit.Number}
}
