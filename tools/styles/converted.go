package main

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
)

const noTailwindScript = "scripts/ci/no-tailwind.sh"

const tailwindFound = 1

func noTailwindCheck(client string) string {
	return filepath.Join(client, "..", "..", "..", noTailwindScript)
}

func stillTailwind(check string, folders []string) ([]string, error) {
	kept := []string{}
	for _, folder := range folders {
		uses, err := usesTailwind(check, folder)
		if err != nil {
			return nil, err
		}
		if uses {
			kept = append(kept, folder)
		}
	}
	return kept, nil
}

func usesTailwind(check, folder string) (bool, error) {
	output, err := exec.Command(check, folder).CombinedOutput()
	if err == nil {
		return false, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == tailwindFound {
		return true, nil
	}
	return false, fmt.Errorf("%s %s: %w: %s", check, folder, err, output)
}
