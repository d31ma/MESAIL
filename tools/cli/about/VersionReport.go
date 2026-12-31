package about

type VersionReport struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func (report VersionReport) Text() string {
	return report.Name + " " + report.Version
}
