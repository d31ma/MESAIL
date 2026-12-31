package command

type ExitCodes struct{}

func (codes ExitCodes) All() []ExitCode {
	return []ExitCode{
		codes.Done(),
		codes.Unexpected(),
		codes.Usage(),
		codes.NotSignedIn(),
		codes.NotAllowed(),
		codes.NotFound(),
		codes.Conflict(),
		codes.NeedsYes(),
		codes.Unavailable(),
		codes.TooManyAttempts(),
	}
}

func (ExitCodes) Done() ExitCode {
	return ExitCode{Number: 0, Code: "done", Meaning: "done"}
}

func (ExitCodes) Unexpected() ExitCode {
	return ExitCode{Number: 1, Code: "unexpected", Meaning: "unexpected error"}
}

func (ExitCodes) Usage() ExitCode {
	return ExitCode{Number: 2, Code: "usage", Meaning: "wrong command or flag"}
}

func (ExitCodes) NotSignedIn() ExitCode {
	return ExitCode{Number: 3, Code: "not_signed_in", Meaning: "not signed in, or the session ended"}
}

func (ExitCodes) NotAllowed() ExitCode {
	return ExitCode{Number: 4, Code: "not_allowed", Meaning: "not allowed for this person or this session"}
}

func (ExitCodes) NotFound() ExitCode {
	return ExitCode{Number: 5, Code: "not_found", Meaning: "not found"}
}

func (ExitCodes) Conflict() ExitCode {
	return ExitCode{Number: 6, Code: "conflict", Meaning: "conflict"}
}

func (ExitCodes) NeedsYes() ExitCode {
	return ExitCode{Number: 7, Code: "needs_yes", Meaning: "needs a person's yes"}
}

func (ExitCodes) Unavailable() ExitCode {
	return ExitCode{Number: 8, Code: "unavailable", Meaning: "server not reachable or unavailable"}
}

func (ExitCodes) TooManyAttempts() ExitCode {
	return ExitCode{Number: 9, Code: "too_many_attempts", Meaning: "too many attempts, try later"}
}
