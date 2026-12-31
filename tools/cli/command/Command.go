package command

type Command struct {
	Name      string                        `json:"name"`
	Summary   string                        `json:"summary"`
	Risk      Risk                          `json:"risk"`
	Arguments []string                      `json:"arguments"`
	Flags     []Flag                        `json:"flags"`
	Output    []Field                       `json:"output"`
	Run       func(Request) (Answer, error) `json:"-"`
}
