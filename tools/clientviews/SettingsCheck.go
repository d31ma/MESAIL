package main

import "path/filepath"

type SettingsCheck struct{}

func (check SettingsCheck) App(folder string) ([]Problem, error) {
	return check.applicationProblems(filepath.Join(folder, "server", "application.json"))
}

func (SettingsCheck) applicationProblems(name string) ([]Problem, error) {
	source, found, err := SettingFile{Name: name}.Read()
	if !found {
		return []Problem{}, err
	}
	return ApplicationFile{Name: name, Source: source}.Problems()
}
