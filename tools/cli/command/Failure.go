package command

type Failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field"`
	Exit    int    `json:"-"`
}

func (failure Failure) Error() string {
	return failure.Code + ": " + failure.Message
}
