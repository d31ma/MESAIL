package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Program struct {
	Arguments []string
}

func (program Program) Run() int {
	return program.exitCode(program.dispatch())
}

func (program Program) dispatch() error {
	if program.writesHashes() {
		return program.writeHashes()
	}
	return program.run()
}

func (program Program) writesHashes() bool {
	return len(program.Arguments) > 1 && program.Arguments[0] == program.hashCommand()
}

func (Program) hashCommand() string {
	return "csp-hashes"
}

func (program Program) writeHashes() error {
	for _, folder := range program.Arguments[1:] {
		if err := (ScriptHashList{}).Write(folder); err != nil {
			return err
		}
	}
	return nil
}

func (program Program) run() error {
	settings, err := SettingsReader{Lookup: os.LookupEnv}.Read()
	if err != nil {
		return err
	}
	handler, err := Assembly{}.Handler(settings)
	if err != nil {
		return err
	}
	server := &http.Server{Addr: settings.Listen, Handler: handler, ReadHeaderTimeout: program.headerTimeout()}
	signals, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	failures := make(chan error, 1)
	go program.listen(server, failures)
	slog.Info("router listening", "address", settings.Listen, "lambdas", len(settings.Services), "upstreams", len(settings.Upstreams))
	return program.wait(signals, server, failures)
}

func (program Program) listen(server *http.Server, failures chan<- error) {
	failures <- program.unlessClosed(server.ListenAndServe())
}

func (Program) unlessClosed(err error) error {
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (program Program) wait(signals context.Context, server *http.Server, failures <-chan error) error {
	select {
	case err := <-failures:
		return err
	case <-signals.Done():
		return program.shutdown(server)
	}
}

func (program Program) shutdown(server *http.Server) error {
	deadline, cancel := context.WithTimeout(context.Background(), program.shutdownTimeout())
	defer cancel()
	slog.Info("router stopping")
	return server.Shutdown(deadline)
}

func (Program) exitCode(err error) int {
	if err != nil {
		slog.Error("router failed", "error", err.Error())
		return 1
	}
	return 0
}

func (Program) headerTimeout() time.Duration {
	return 10 * time.Second
}

func (Program) shutdownTimeout() time.Duration {
	return 20 * time.Second
}
