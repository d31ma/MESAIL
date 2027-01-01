package application

import (
	"cmp"
	"errors"
	"flag"
	"io"
	"slices"
	"strings"

	"mesail.dev/tools/cli/command"
)

type Reader struct {
	Commands []command.Command
}

func (reader Reader) Read(line Line) (command.Command, command.Request, error) {
	chosen, rest, err := reader.find(line.Words)
	if err != nil {
		return chosen, command.Request{}, err
	}
	request, err := reader.request(chosen, rest, line.Literal)
	request.JSON = line.JSON
	return chosen, request, cmp.Or(err, reader.lineFailure(line))
}

func (reader Reader) find(words []string) (command.Command, []string, error) {
	position := reader.position(words)
	if position < 0 {
		return command.Command{}, nil, reader.usage("unknown command, see mesail describe")
	}
	chosen := reader.Commands[position]
	return chosen, words[len(strings.Fields(chosen.Name)):], nil
}

func (reader Reader) position(words []string) int {
	return slices.IndexFunc(reader.Commands, func(each command.Command) bool { return reader.named(each, words) })
}

func (Reader) named(each command.Command, words []string) bool {
	name := strings.Fields(each.Name)
	return slices.Equal(name, words[:min(len(name), len(words))])
}

func (reader Reader) request(chosen command.Command, values []string, literal []string) (command.Request, error) {
	set := reader.flagSet(chosen)
	arguments, failure := reader.arguments(set, values)
	request := command.Request{Arguments: append(arguments, literal...), Flags: reader.given(set)}
	return request, cmp.Or(reader.flagFailure(failure), reader.repeatFailure(set), reader.countFailure(chosen, request))
}

func (reader Reader) flagSet(chosen command.Command) *flag.FlagSet {
	set := flag.NewFlagSet(chosen.Name, flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.Usage = func() {}
	reader.declare(set, chosen.Flags)
	reader.declareOne(set, command.GlobalFlags{}.Server())
	reader.counted(set)
	return set
}

func (Reader) counted(set *flag.FlagSet) {
	set.VisitAll(func(each *flag.Flag) { each.Value = &Counted{Value: each.Value} })
}

func (reader Reader) declare(set *flag.FlagSet, flags []command.Flag) {
	for _, each := range flags {
		reader.declareOne(set, each)
	}
}

func (Reader) declareOne(set *flag.FlagSet, declared command.Flag) {
	if declared.TakesValue {
		set.String(declared.Name, "", declared.Summary)
		return
	}
	set.Bool(declared.Name, false, declared.Summary)
}

func (reader Reader) arguments(set *flag.FlagSet, values []string) ([]string, error) {
	arguments := []string{}
	var failures error
	for len(values) > 0 {
		argument, rest, failure := reader.step(set, values)
		arguments = append(arguments, argument...)
		failures = errors.Join(failures, failure)
		values = rest
	}
	return arguments, failures
}

func (Reader) step(set *flag.FlagSet, values []string) ([]string, []string, error) {
	failure := set.Parse(values)
	left := set.Args()
	taken := min(1, len(left))
	return left[:taken], left[taken:], failure
}

func (Reader) given(set *flag.FlagSet) map[string]string {
	flags := map[string]string{}
	set.Visit(func(each *flag.Flag) { flags[each.Name] = each.Value.String() })
	return flags
}

func (reader Reader) flagFailure(failure error) error {
	if failure != nil {
		return reader.usage("wrong flag, see mesail describe")
	}
	return nil
}

func (reader Reader) repeatFailure(set *flag.FlagSet) error {
	var failures error
	set.Visit(func(each *flag.Flag) { failures = cmp.Or(failures, reader.once(each)) })
	return failures
}

func (reader Reader) once(each *flag.Flag) error {
	if each.Value.(*Counted).Times > 1 {
		return reader.repeated(each.Name)
	}
	return nil
}

func (reader Reader) lineFailure(line Line) error {
	if line.JSONRepeated {
		return reader.repeated(command.GlobalFlags{}.JSON().Name)
	}
	return nil
}

func (reader Reader) repeated(name string) error {
	return reader.usage("the flag --" + name + " is given more than once, give it once")
}

func (reader Reader) countFailure(chosen command.Command, request command.Request) error {
	if len(request.Arguments) != len(chosen.Arguments) {
		return reader.usage("wrong number of arguments, see mesail describe")
	}
	return nil
}

func (Reader) usage(message string) error {
	return command.ExitCodes{}.Usage().Failure(message)
}
