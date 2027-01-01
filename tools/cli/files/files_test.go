package files_test

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/files"
	"mesail.dev/tools/cli/internal/fake"
)

const (
	signature = "link-signature-value"
	blob      = "/blobs/example.test/stored?signature=" + signature
	digest    = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
)

func linkTo(address string) string {
	return `{"url":"` + address + blob + `","expiresAt":"2026-12-31T10:00:00Z"}`
}

func serving(t *testing.T, page http.HandlerFunc) *fake.World {
	t.Helper()
	world := fake.SignedIn(t, map[string]string{})
	world.Replies["GET attachments/att_1"] = linkTo(world.Address)
	world.Replies["GET messaging/messages/msg_1/original"] = linkTo(world.Address)
	world.Pages = map[string]http.HandlerFunc{"GET " + blob: page}
	return world
}

func content(disposition string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "" {
			writer.WriteHeader(http.StatusForbidden)
			return
		}
		writer.Header().Set("Content-Disposition", disposition)
		_, _ = io.WriteString(writer, "hello")
	}
}

func named(name string) http.HandlerFunc {
	return content(mime.FormatMediaType("attachment", map[string]string{"filename": name}))
}

func expect(world *fake.World, want int, values ...string) string {
	world.T.Helper()
	output := world.Expect(files.Commands{Environment: world.Environment()}.List(), want, values...)
	if strings.Contains(output, signature) {
		world.T.Fatalf("the link signature was shown: %s", output)
	}
	return output
}

func entries(t *testing.T, folder string) string {
	t.Helper()
	found, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, each := range found {
		names = append(names, each.Name())
	}
	return strings.Join(names, "|")
}

func holds(t *testing.T, path string, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s holds %q, want %q (%v)", path, got, want, err)
	}
}

func private(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("%s must be 0600: %v %v", path, info, err)
	}
}

func savedAs(t *testing.T, page http.HandlerFunc, want string) {
	t.Helper()
	outer := t.TempDir()
	folder := filepath.Join(outer, "chosen")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	expect(serving(t, page), 0, "attachment", "get", "att_1", "--out", folder)
	if got := entries(t, folder); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := entries(t, outer); got != "chosen" {
		t.Fatalf("something left the folder: %q", got)
	}
}

func refused(t *testing.T, page http.HandlerFunc, want int, further ...string) {
	t.Helper()
	folder := t.TempDir()
	expect(serving(t, page), want, append([]string{"attachment", "get", "att_1", "--out", folder}, further...)...)
	if got := entries(t, folder); got != "" {
		t.Fatalf("a file was left: %q", got)
	}
}

func TestGetSavesTheFileForItsOwnerOnly(t *testing.T) {
	folder := t.TempDir()
	world := serving(t, named("report.pdf"))
	output := expect(world, 0, "attachment", "get", "att_1", "--out", folder, "--json")
	world.Holds(output, `"path":"`+filepath.Join(folder, "att_1-report.pdf")+`"`, `"size":5`, `"sha256":"`+digest+`"`)
	holds(t, filepath.Join(folder, "att_1-report.pdf"), "hello")
	private(t, filepath.Join(folder, "att_1-report.pdf"))
}

func TestGetPrintsTheFileInText(t *testing.T) {
	folder := t.TempDir()
	world := serving(t, named("report.pdf"))
	world.Holds(expect(world, 0, "attachment", "get", "att_1", "--out", folder), "att_1-report.pdf  5 bytes  sha256 "+digest)
}

func TestAPathInTheNameStaysInTheFolder(t *testing.T) {
	savedAs(t, named("../../escape"), "att_1-escape")
}

func TestAWindowsPathInTheNameStaysInTheFolder(t *testing.T) {
	savedAs(t, named(`..\..\escape`), "att_1-escape")
}

func TestARootedNameStaysInTheFolder(t *testing.T) {
	savedAs(t, named("/etc/passwd"), "att_1-passwd")
}

func TestASenderCannotChooseTheWholeName(t *testing.T) {
	savedAs(t, named("CLAUDE.md"), "att_1-CLAUDE.md")
}

func TestAHiddenNameIsMadeVisible(t *testing.T) {
	savedAs(t, named(".zshrc"), "att_1-zshrc")
}

func TestTwoDotsGiveTheIdentifier(t *testing.T) {
	savedAs(t, named(".."), "att_1")
}

func TestAFolderNameGivesTheIdentifier(t *testing.T) {
	savedAs(t, named("docs/"), "att_1")
}

func TestNoNameGivesTheIdentifier(t *testing.T) {
	savedAs(t, content(""), "att_1")
}

func TestControlCodesLeaveTheName(t *testing.T) {
	savedAs(t, named("a\x1b[31m\u202e\n.pdf"), "att_1-a[31m.pdf")
}

func TestALongNameIsCut(t *testing.T) {
	savedAs(t, named(strings.Repeat("a", 193)+"éé"), "att_1-"+strings.Repeat("a", 193))
}

func TestAnExistingFileIsNotReplaced(t *testing.T) {
	folder := t.TempDir()
	world := serving(t, named("report.pdf"))
	world.Write(filepath.Join(folder, "att_1-report.pdf"), "old", 0o600)
	expect(world, 6, "attachment", "get", "att_1", "--out", folder)
	holds(t, filepath.Join(folder, "att_1-report.pdf"), "old")
}

func TestALinkInTheFolderIsNotFollowed(t *testing.T) {
	folder, outside := t.TempDir(), filepath.Join(t.TempDir(), "outside")
	world := serving(t, named("report.pdf"))
	if err := os.Symlink(outside, filepath.Join(folder, "att_1-report.pdf")); err != nil {
		t.Fatal(err)
	}
	expect(world, 6, "attachment", "get", "att_1", "--out", folder)
	if _, err := os.Stat(outside); !os.IsNotExist(err) {
		t.Fatalf("the file outside was written: %v", err)
	}
}

func elsewhere(t *testing.T, asked *int) string {
	t.Helper()
	listening := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { *asked++ }))
	t.Cleanup(listening.Close)
	return listening.URL
}

func TestALinkToAnotherAddressIsNotFetched(t *testing.T) {
	asked, folder := 0, t.TempDir()
	world := serving(t, named("report.pdf"))
	world.Replies["GET attachments/att_1"] = linkTo(elsewhere(t, &asked))
	expect(world, 1, "attachment", "get", "att_1", "--out", folder)
	if asked != 0 || entries(t, folder) != "" {
		t.Fatalf("asked %d, files %q", asked, entries(t, folder))
	}
}

func TestARedirectIsNotFollowed(t *testing.T) {
	asked := 0
	target := elsewhere(t, &asked)
	refused(t, func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, target, http.StatusFound)
	}, 1)
	if asked != 0 {
		t.Fatalf("asked %d", asked)
	}
}

func TestARefusedLinkLeavesNoFile(t *testing.T) {
	refused(t, func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusForbidden) }, 4)
}

func TestACutDownloadLeavesNoFile(t *testing.T) {
	refused(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Length", "10")
		_, _ = io.WriteString(writer, "abc")
	}, 8)
}

func TestAClosedConnectionLeavesNoFile(t *testing.T) {
	refused(t, func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, 8)
}

func TestTheExpectedChecksumKeepsTheFile(t *testing.T) {
	folder := t.TempDir()
	expect(serving(t, named("report.pdf")), 0, "attachment", "get", "att_1", "--out", folder, "--sha256", strings.ToUpper(digest))
	holds(t, filepath.Join(folder, "att_1-report.pdf"), "hello")
}

func TestAnotherChecksumLeavesNoFile(t *testing.T) {
	refused(t, named("report.pdf"), 6, "--sha256", strings.Repeat("0", 64))
}

func asksNothing(t *testing.T, values ...string) {
	t.Helper()
	world := serving(t, named("report.pdf"))
	expect(world, 2, values...)
	if len(world.Received) != 0 {
		t.Fatalf("got %v", world.Received)
	}
}

func TestAShortChecksumAsksNothing(t *testing.T) {
	asksNothing(t, "attachment", "get", "att_1", "--out", t.TempDir(), "--sha256", "abcd")
}

func TestAChecksumThatIsNotHexAsksNothing(t *testing.T) {
	asksNothing(t, "attachment", "get", "att_1", "--out", t.TempDir(), "--sha256", strings.Repeat("z", 64))
}

func TestNoFolderAsksNothing(t *testing.T) {
	asksNothing(t, "attachment", "get", "att_1")
}

func TestAMissingFolderAsksNothing(t *testing.T) {
	asksNothing(t, "mail", "original", "msg_1", "--out", filepath.Join(t.TempDir(), "missing"))
}

func TestAFileAsTheFolderAsksNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	asksNothing(t, "mail", "original", "msg_1", "--out", path)
}

func TestOriginalSavesTheEmail(t *testing.T) {
	folder := t.TempDir()
	world := serving(t, named("message.eml"))
	world.Holds(expect(world, 0, "mail", "original", "msg_1", "--out", folder, "--json"), `"size":5`)
	holds(t, filepath.Join(folder, "msg_1.eml"), "hello")
	private(t, filepath.Join(folder, "msg_1.eml"))
}

func TestAChatMessageHasNoOriginal(t *testing.T) {
	expect(fake.SignedIn(t, nil), 5, "mail", "original", "msg_2", "--out", t.TempDir())
}

func TestDownloadsNeedASession(t *testing.T) {
	expect(fake.SignedOut(t, nil), 3, "attachment", "get", "att_1", "--out", t.TempDir())
}

func TestAFileOverTheLimitIsNotKept(t *testing.T) {
	folder := t.TempDir()
	_, err := files.Saver{Folder: folder, Largest: 4}.Save("big", strings.NewReader("hello"))
	if err == nil || entries(t, folder) != "" {
		t.Fatalf("got %v and %q", err, entries(t, folder))
	}
}

type looking func()

func (look looking) Read([]byte) (int, error) {
	look()
	return 0, io.EOF
}

func halfway(between func()) io.Reader {
	return io.MultiReader(strings.NewReader("hel"), looking(between), strings.NewReader("lo"))
}

func TestTheNameAppearsOnlyWhenTheFileIsWhole(t *testing.T) {
	folder, during := t.TempDir(), ""
	_, err := files.Saver{Folder: folder, Largest: 9}.Save("report", halfway(func() { during = entries(t, folder) }))
	if err != nil || slices.Contains(strings.Split(during, "|"), "report") {
		t.Fatalf("got %v, during the download the folder held %q", err, during)
	}
	holds(t, filepath.Join(folder, "report"), "hello")
	private(t, filepath.Join(folder, "report"))
	if got := entries(t, folder); got != "report" {
		t.Fatalf("got %q", got)
	}
}

func TestAFileThatAppearsDuringTheDownloadIsNotReplaced(t *testing.T) {
	folder := t.TempDir()
	taken := filepath.Join(folder, "report")
	_, err := files.Saver{Folder: folder, Largest: 9}.Save("report", halfway(func() {
		if failure := os.WriteFile(taken, []byte("old"), 0o600); failure != nil {
			t.Fatal(failure)
		}
	}))
	failure := command.Failure{}
	if !errors.As(err, &failure) || failure.Exit != (command.ExitCodes{}).Conflict().Number {
		t.Fatalf("got %v", err)
	}
	holds(t, taken, "old")
	if got := entries(t, folder); got != "report" {
		t.Fatalf("got %q", got)
	}
}

func TestAFolderThatIsGoneIsRefused(t *testing.T) {
	_, err := files.Saver{Folder: filepath.Join(t.TempDir(), "gone"), Largest: 4}.Save("a", strings.NewReader("a"))
	if err == nil {
		t.Fatal("want an error")
	}
}

func TestAFolderThatCannotBeWrittenIsRefused(t *testing.T) {
	folder := t.TempDir()
	if err := os.Chmod(folder, 0o500); err != nil {
		t.Fatal(err)
	}
	expect(serving(t, named("report.pdf")), 1, "attachment", "get", "att_1", "--out", folder)
}

func TestThePathIsMarkedUntrusted(t *testing.T) {
	for _, each := range (files.Commands{}).List() {
		if !each.Output[0].Untrusted || each.Risk != "file" {
			t.Fatalf("%s must mark its path and its risk", each.Name)
		}
	}
}
