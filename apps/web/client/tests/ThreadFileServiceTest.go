// @Test(ThreadTestSetup, {"partition":"tests"})
type ThreadFileServiceTest struct {
	behaviors *BehaviorContext
}

func (test *ThreadFileServiceTest) files() *ThreadFileService {
	setup := ThreadTestSetup{}
	return setup.Files(test.behaviors, setup.Remote(test.behaviors, 3600000, "key-1"))
}

func (test *ThreadFileServiceTest) attached(fileName string) *ThreadFileService {
	files := test.files()
	ThreadTestSetup{}.Attach(files, fileName)
	return files
}

func (test *ThreadFileServiceTest) TestAPickedFileIsListedInTheThreadOnly() {
	files := test.attached("plan.pdf")
	Assert.Equals("plan.pdf", files.Uploads[0].FileName)
	Assert.Equals(0, len(files.uploads.In("")))
}

func (test *ThreadFileServiceTest) TestAPickForTheComposerDoesNotReachTheThread() {
	files := test.files()
	files.FileChosen(FilePicked{Id: "f1", Name: "plan.pdf", Size: 10})
	Assert.Equals(0, len(files.Uploads))
}

func (test *ThreadFileServiceTest) TestARemovedFileLeavesTheThread() {
	files := test.attached("plan.pdf")
	files.RemoveUpload("plan.pdf")
	Assert.Equals(0, len(files.Uploads))
}

func (test *ThreadFileServiceTest) TestARetriedFileStaysInTheReply() {
	files := test.attached("plan.pdf")
	files.RetryUpload("plan.pdf")
	Assert.Equals("plan.pdf", files.Uploads[0].FileName)
}

func (test *ThreadFileServiceTest) TestAnUploadingFileHoldsBackTheReply() {
	files := test.attached("plan.pdf")
	Assert.IsTrue(!files.AllowsReply("Here it is"))
	Assert.Equals("Wait until every file finishes uploading, then send again.", files.ProblemText)
}

func (test *ThreadFileServiceTest) TestAFinishedFileGoesWithTheReply() {
	files := test.attached("plan.pdf")
	files.Uploaded(UploadFinished{Id: "f1", Status: 200})
	Assert.IsTrue(files.AllowsReply(""))
	Assert.Equals([]string{"att-plan.pdf"}, files.AttachmentIds())
}

func (test *ThreadFileServiceTest) TestClearDropsTheFilesOfTheReply() {
	files := test.attached("plan.pdf")
	files.Clear()
	Assert.Equals(0, len(files.Uploads))
}

func (test *ThreadFileServiceTest) TestAFileOfAReplyCanBeDownloaded() {
	files := test.files()
	files.Download("a1")
	Assert.Equals("a1", files.DownloadId)
	Assert.Equals("http://127.0.0.1/blobs/a1", files.DownloadUrl)
}

func (test *ThreadFileServiceTest) TestAFailedDownloadOfAReplyFileSaysWhatToDo() {
	files := test.files()
	files.Download("gone")
	Assert.Equals("We could not get the file. Try again.", files.ProblemText)
}

func (test *ThreadFileServiceTest) TestResetForgetsTheDownload() {
	files := test.files()
	files.Download("a1")
	files.Reset()
	Assert.Equals("", files.DownloadId)
	Assert.Equals("", files.DownloadUrl)
}

func (test *ThreadFileServiceTest) TestAChooserThatDoesNotOpenInTheThreadShowsAProblem() {
	BrowserFakes{}.Answer("files", "pick", nil)
	files := test.files()
	files.Attach()
	files.CallFailed(BrowserCallFailed{Api: "files", Call: "pick"})
	Assert.IsTrue(files.ProblemText != "")
}
