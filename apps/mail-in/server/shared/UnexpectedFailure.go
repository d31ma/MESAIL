type UnexpectedFailure struct {
}

func (failure *UnexpectedFailure) Error() string {
	return "Something went wrong."
}

func (failure *UnexpectedFailure) Number() int {
	return 2500
}
