package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type ClientCheck struct{}

func (check ClientCheck) Apps(appFolders []string) ([]Problem, error) {
	return check.namedAppsProblems(appFolders)
}

func (check ClientCheck) namedAppsProblems(appFolders []string) ([]Problem, error) {
	if len(appFolders) == 0 {
		return nil, errors.New("no page file: no app folder was given")
	}
	return check.appsProblems(appFolders)
}

func (check ClientCheck) appsProblems(appFolders []string) ([]Problem, error) {
	problems := []Problem{}
	for _, folder := range appFolders {
		found, err := check.appProblems(folder)
		if err != nil {
			return nil, err
		}
		problems = append(problems, found...)
	}
	return problems, nil
}

func (check ClientCheck) appProblems(folder string) ([]Problem, error) {
	clientProblems, err := check.clientProblems(folder)
	if err != nil {
		return nil, err
	}
	settingProblems, err := SettingsCheck{}.App(folder)
	if err != nil {
		return nil, err
	}
	return append(clientProblems, settingProblems...), nil
}

func (check ClientCheck) clientProblems(folder string) ([]Problem, error) {
	if check.serverOnly(folder) {
		return []Problem{}, nil
	}
	return check.tacProblems(filepath.Join(folder, "client"))
}

func (check ClientCheck) serverOnly(folder string) bool {
	return check.exists(filepath.Join(folder, "server")) && !check.exists(filepath.Join(folder, "client"))
}

func (ClientCheck) exists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

func (check ClientCheck) tacProblems(client string) ([]Problem, error) {
	manifestProblems, err := check.manifestProblems(filepath.Join(client, "manifest.json"))
	if err != nil {
		return nil, err
	}
	viewProblems, err := check.pageViewProblems(client)
	if err != nil {
		return nil, err
	}
	return append(manifestProblems, viewProblems...), nil
}

func (ClientCheck) manifestProblems(name string) ([]Problem, error) {
	source, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return ManifestFile{Name: name, Source: source}.Problems()
}

func (check ClientCheck) pageViewProblems(client string) ([]Problem, error) {
	names, err := check.viewFiles(client)
	if err != nil {
		return nil, err
	}
	if err := check.requirePageFile(filepath.Join(client, "pages"), names); err != nil {
		return nil, err
	}
	return check.allViewProblems(client, names)
}

func (check ClientCheck) allViewProblems(client string, names []string) ([]Problem, error) {
	valueProblems, err := check.problemsInViews(names)
	if err != nil {
		return nil, err
	}
	ruleProblems, err := check.ruleProblems(client, names)
	return append(valueProblems, ruleProblems...), err
}

func (ClientCheck) ruleProblems(client string, names []string) ([]Problem, error) {
	missing, err := StyleRuleCheck{Client: client}.Problems(names)
	if err != nil {
		return nil, err
	}
	unused, err := UnusedRuleCheck{Client: client}.Problems()
	return append(missing, unused...), err
}

func (ClientCheck) requirePageFile(pages string, names []string) error {
	inPages := func(name string) bool { return strings.HasPrefix(name, pages+string(filepath.Separator)) }
	if !slices.ContainsFunc(names, inPages) {
		return fmt.Errorf("no page file: %s holds no view.html", pages)
	}
	return nil
}

func (check ClientCheck) viewFiles(client string) ([]string, error) {
	names := []string{}
	err := filepath.WalkDir(client, func(name string, entry fs.DirEntry, walkError error) error {
		names = append(names, check.viewName(name, entry)...)
		return walkError
	})
	return names, err
}

func (ClientCheck) viewName(name string, entry fs.DirEntry) []string {
	if entry == nil || entry.IsDir() || entry.Name() != "view.html" {
		return nil
	}
	return []string{name}
}

func (check ClientCheck) problemsInViews(names []string) ([]Problem, error) {
	problems := []Problem{}
	for _, name := range names {
		found, err := check.viewFileProblems(name)
		if err != nil {
			return nil, err
		}
		problems = append(problems, found...)
	}
	return problems, nil
}

func (ClientCheck) viewFileProblems(name string) ([]Problem, error) {
	source, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return ViewFile{Name: name, Source: string(source)}.Problems(), nil
}
