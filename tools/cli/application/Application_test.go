package application

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"testing"

	"mesail.dev/tools/cli/command"
)

type run struct {
	code   int
	output string
	errors string
}

func start(commands []command.Command, values ...string) run {
	output, failures := &bytes.Buffer{}, &bytes.Buffer{}
	code := Application{Commands: commands, Output: output, Errors: failures}.Run(values)
	return run{code: code, output: output.String(), errors: failures.String()}
}

func installed(values ...string) run {
	return start(Catalog{}.Commands(), values...)
}

func returning(failure error) []command.Command {
	return []command.Command{{Name: "probe", Run: func(command.Request) (command.Answer, error) {
		return command.Answer{Data: echo{}}, failure
	}}}
}

func expectCode(t *testing.T, got run, want int) {
	t.Helper()
	if got.code != want {
		t.Fatalf("got %d, want %d", got.code, want)
	}
}

type echo struct {
	Words []string          `json:"words"`
	Flags map[string]string `json:"flags"`
}

func (echo echo) Text() string {
	return fmt.Sprint(echo.Words, echo.Flags)
}

func reading() []command.Command {
	return []command.Command{{
		Name:      "mail show",
		Arguments: []string{"conversation"},
		Flags:     []command.Flag{{Name: "limit", TakesValue: true}, {Name: "all"}},
		Run: func(request command.Request) (command.Answer, error) {
			return command.Answer{Data: echo{Words: request.Arguments, Flags: request.Flags}, NextCursor: "next"}, nil
		},
	}}
}

func golden(t *testing.T, name string) string {
	t.Helper()
	content, failure := os.ReadFile("testdata/" + name)
	if failure != nil {
		t.Fatal(failure)
	}
	return string(content)
}

func expect(t *testing.T, got run, want run) {
	t.Helper()
	if got != want {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestVersionMatchesGoldenJSON(t *testing.T) {
	expect(t, installed("version", "--json"), run{output: golden(t, "version.json")})
}

func TestDescribeMatchesGoldenJSON(t *testing.T) {
	expect(t, installed("--json", "describe"), run{output: golden(t, "describe.json")})
}

func TestVersionPrintsText(t *testing.T) {
	expect(t, installed("version"), run{output: "mesail development\n"})
}

func TestDescribePrintsOneLinePerCommand(t *testing.T) {
	expect(t, installed("describe"), run{output: "version: Print the version of this tool\nsignin: Sign in, a person types the password\nsignout: End the session and delete its kept key\nstatus: Show the server, person, domain and session kind\ndomain list: List your domains\ndomain use: Switch the active domain\nmail list: List your conversations\nmail show: Show the email of one conversation, newest first\nmail thread: Show the email of the thread that holds one message\nmail mark-read: Move your read position to one message\nsearch: Search your messages, newest first\npeople find: Find people of your domain\npeople resolve: Show what kind of address one address is\nchannel list: List the channels you can see\nhealth: Show which services of the server work, no sign-in needed\nattachment get: Save one attachment in a folder\nmail original: Save the raw email of one message in a folder\ndraft new: Write a draft to a new local file, nothing is sent\ndraft show: Show a draft file, nothing is sent\ndraft check: Ask the server about each recipient of a draft, nothing is sent\nlisten: Print one line for each change to your email until stopped; you can look active meanwhile\nadmin domain list: List every domain of the server, for an operator\nadmin domain show: Show one domain, for an operator\nadmin person list: List every person of the server, for an operator\nadmin member list: List the members of your domain, an admin also sees the account fields\nadmin member show: Show one member of your domain\ndescribe: Print every command, flag, output field and exit code\n"})
}

func TestExitCode0Done(t *testing.T) {
	expectCode(t, start(returning(nil), "probe", "--json"), 0)
}

func TestExitCode1Unexpected(t *testing.T) {
	expectCode(t, start(returning(errors.New("a private detail")), "probe", "--json"), 1)
}

func TestExitCode2Usage(t *testing.T) {
	expectCode(t, start(returning(command.ExitCodes{}.Usage().Failure("m")), "probe", "--json"), 2)
}

func TestExitCode3NotSignedIn(t *testing.T) {
	expectCode(t, start(returning(command.ExitCodes{}.NotSignedIn().Failure("m")), "probe", "--json"), 3)
}

func TestExitCode4NotAllowed(t *testing.T) {
	expectCode(t, start(returning(command.ExitCodes{}.NotAllowed().Failure("m")), "probe", "--json"), 4)
}

func TestExitCode5NotFound(t *testing.T) {
	expectCode(t, start(returning(command.ExitCodes{}.NotFound().Failure("m")), "probe", "--json"), 5)
}

func TestExitCode6Conflict(t *testing.T) {
	expectCode(t, start(returning(command.ExitCodes{}.Conflict().Failure("m")), "probe", "--json"), 6)
}

func TestExitCode7NeedsYes(t *testing.T) {
	expectCode(t, start(returning(command.ExitCodes{}.NeedsYes().Failure("m")), "probe", "--json"), 7)
}

func TestExitCode8Unavailable(t *testing.T) {
	expectCode(t, start(returning(command.ExitCodes{}.Unavailable().Failure("m")), "probe", "--json"), 8)
}

func TestExitCode9TooManyAttempts(t *testing.T) {
	expectCode(t, start(returning(command.ExitCodes{}.TooManyAttempts().Failure("m")), "probe", "--json"), 9)
}

func TestFailureHasTheFixedShape(t *testing.T) {
	failure := command.ExitCodes{}.Conflict().Failure("recipients changed")
	failure.Code = "recipients_changed"
	expect(t, start(returning(fmt.Errorf("send: %w", failure)), "probe", "--json"), run{
		code:   6,
		output: `{"schema":1,"ok":false,"error":{"code":"recipients_changed","message":"recipients changed","field":""}}` + "\n",
	})
}

func TestFailureGoesToErrorsWithoutJSON(t *testing.T) {
	failure := command.ExitCodes{}.NotFound().Failure("no such message")
	expect(t, start(returning(failure), "probe"), run{code: 5, errors: "mesail: no such message\n"})
}

func TestUnexpectedErrorHidesItsText(t *testing.T) {
	expect(t, start(returning(errors.New("a private detail")), "probe"), run{code: 1, errors: "mesail: unexpected error\n"})
}

func TestPanicIsAnUnexpectedError(t *testing.T) {
	broken := []command.Command{{Name: "probe", Run: func(command.Request) (command.Answer, error) {
		panic("a private detail")
	}}}
	expect(t, start(broken, "probe"), run{code: 1, errors: "mesail: unexpected error\n"})
}

func TestUnknownCommandIsAUsageErrorThatRepeatsNothing(t *testing.T) {
	expect(t, start(reading(), "hidden-value"), run{code: 2, errors: "mesail: unknown command, see mesail describe\n"})
}

func TestUnknownFlagIsAUsageErrorThatRepeatsNothing(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "1", "--hidden-value"), run{code: 2, errors: "mesail: wrong flag, see mesail describe\n"})
}

func TestExtraArgumentIsAUsageErrorThatRepeatsNothing(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "1", "hidden-value"), run{code: 2, errors: "mesail: wrong number of arguments, see mesail describe\n"})
}

func TestNoWordsIsAUsageErrorThatRepeatsNothing(t *testing.T) {
	expect(t, start(reading()), run{code: 2, errors: "mesail: unknown command, see mesail describe\n"})
}

func TestHalfACommandNameIsAUsageErrorThatRepeatsNothing(t *testing.T) {
	expect(t, start(reading(), "mail"), run{code: 2, errors: "mesail: unknown command, see mesail describe\n"})
}

func TestMissingArgumentIsAUsageErrorThatRepeatsNothing(t *testing.T) {
	expect(t, start(reading(), "mail", "show"), run{code: 2, errors: "mesail: wrong number of arguments, see mesail describe\n"})
}

func TestMissingFlagValueIsAUsageErrorThatRepeatsNothing(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "1", "--limit"), run{code: 2, errors: "mesail: wrong flag, see mesail describe\n"})
}

func read(data string) run {
	return run{output: `{"schema":1,"ok":true,"data":` + data + `,"nextCursor":"next"}` + "\n"}
}

func TestFlagsAroundAnArgument(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "--limit", "5", "7", "--all", "--json"), read(`{"words":["7"],"flags":{"all":"true","limit":"5"}}`))
}

func TestFlagWithAnEqualsSign(t *testing.T) {
	expect(t, start(reading(), "--json", "mail", "show", "7", "--limit=5"), read(`{"words":["7"],"flags":{"limit":"5"}}`))
}

func TestFlagAfterTheEndMarkIsAnArgument(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "--json", "--", "--all"), read(`{"words":["--all"],"flags":{}}`))
}

func TestJSONFlagAfterTheEndMarkIsAnArgument(t *testing.T) {
	expect(t, start(reading(), "--json", "mail", "show", "--", "--json"), read(`{"words":["--json"],"flags":{}}`))
}

func twice(name string) run {
	return run{code: 2, errors: "mesail: the flag --" + name + " is given more than once, give it once\n"}
}

func TestARepeatedValueFlagIsRefused(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "7", "--limit", "5", "--limit=9"), twice("limit"))
}

func TestARepeatedSwitchIsRefused(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "7", "--all", "--all=false"), twice("all"))
}

func TestOneDashAndTwoDashesNameTheSameFlag(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "-limit", "5", "7", "--limit", "9"), twice("limit"))
}

func TestARepeatedServerIsRefused(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "7", "--server", "hidden-one", "--server", "hidden-two"), twice("server"))
}

func TestARepeatedJSONFlagIsRefusedInJSON(t *testing.T) {
	expect(t, start(reading(), "--json", "mail", "show", "7", "--json"), run{
		code:   2,
		output: `{"schema":1,"ok":false,"error":{"code":"usage","message":"the flag --json is given more than once, give it once","field":""}}` + "\n",
	})
}

func TestAFlagAndTheSameWordAfterTheEndMarkAreNotARepeat(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "--all", "--json", "--", "--all"), read(`{"words":["--all"],"flags":{"all":"true"}}`))
}

func TestASwitchKeepsItsPlainValue(t *testing.T) {
	expect(t, start(reading(), "mail", "show", "7", "--all=1", "--json"), read(`{"words":["7"],"flags":{"all":"true"}}`))
}

type closed struct{}

func (closed) Write([]byte) (int, error) {
	return 0, errors.New("closed")
}

func TestClosedOutputIsAnUnexpectedError(t *testing.T) {
	code := Application{Commands: reading(), Output: closed{}, Errors: closed{}}.Run([]string{"mail", "show", "1"})
	expectCode(t, run{code: code}, 1)
}

func TestMessageFromTheServerHasNoControlCodes(t *testing.T) {
	failure := command.ExitCodes{}.NotFound().Failure("no\x1b[2J such\r\n\u202emessage")
	expect(t, start(returning(failure), "probe"), run{code: 5, errors: "mesail: no[2J suchmessage\n"})
}
