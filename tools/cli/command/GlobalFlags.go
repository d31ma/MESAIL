package command

type GlobalFlags struct{}

func (flags GlobalFlags) All() []Flag {
	return []Flag{flags.JSON(), flags.Server()}
}

func (GlobalFlags) JSON() Flag {
	return Flag{Name: "json", Summary: "Print one JSON document"}
}

func (GlobalFlags) Server() Flag {
	return Flag{Name: "server", Summary: "Address of the MESAIL server", TakesValue: true}
}
