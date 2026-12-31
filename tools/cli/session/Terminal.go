package session

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"mesail.dev/tools/cli/command"
)

type Terminal struct {
	Input  *os.File
	Output io.Writer
	Stty   string
}

func (terminal Terminal) Check() error {
	_, err := terminal.saved()
	return err
}

func (terminal Terminal) Line(prompt string) (string, error) {
	fmt.Fprint(terminal.Output, prompt)
	return terminal.typed()
}

func (terminal Terminal) Hidden(prompt string) (string, error) {
	saved, err := terminal.saved()
	if err != nil {
		return "", err
	}
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(interrupted)
	defer terminal.settings(saved)
	if _, err := terminal.settings("-echo"); err != nil {
		return "", err
	}
	defer fmt.Fprintln(terminal.Output)
	fmt.Fprint(terminal.Output, prompt)
	return terminal.awaited(interrupted)
}

func (terminal Terminal) saved() (string, error) {
	return terminal.settings("-g")
}

func (terminal Terminal) settings(value string) (string, error) {
	stty := exec.Command(terminal.Stty, value)
	stty.Stdin = terminal.Input
	output, err := stty.Output()
	if err != nil {
		return "", command.ExitCodes{}.NeedsYes().Failure("a person must type this in a terminal")
	}
	return strings.TrimSpace(string(output)), nil
}

func (terminal Terminal) awaited(interrupted <-chan os.Signal) (string, error) {
	read := make(chan Entry, 1)
	go terminal.deliver(read)
	select {
	case entry := <-read:
		return entry.Value, entry.Failure
	case <-interrupted:
		return "", command.ExitCodes{}.NeedsYes().Failure("stopped before the answer was typed")
	}
}

func (terminal Terminal) deliver(read chan<- Entry) {
	value, err := terminal.typed()
	read <- Entry{Value: value, Failure: err}
}

func (terminal Terminal) typed() (string, error) {
	line := []byte{}
	letter, err := terminal.next()
	for err == nil && letter != '\n' {
		line = append(line, letter)
		letter, err = terminal.next()
	}
	return terminal.ended(line, err)
}

func (terminal Terminal) next() (byte, error) {
	letter := make([]byte, 1)
	_, err := io.ReadFull(terminal.Input, letter)
	return letter[0], err
}

func (Terminal) ended(line []byte, err error) (string, error) {
	if err != nil {
		return "", command.ExitCodes{}.NeedsYes().Failure("nothing was typed")
	}
	return strings.TrimSuffix(string(line), "\r"), nil
}
