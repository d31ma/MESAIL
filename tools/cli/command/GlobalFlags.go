package command

type GlobalFlags struct{}

func (flags GlobalFlags) All() []Flag {
	return []Flag{flags.JSON()}
}

func (GlobalFlags) JSON() Flag {
	return Flag{Name: "json", Summary: "Print one JSON document"}
}
