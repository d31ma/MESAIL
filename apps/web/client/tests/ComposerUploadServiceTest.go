// @Test(ComposerTestSetup, {"partition":"tests"})
type ComposerUploadServiceTest struct {
	behaviors *BehaviorContext
}

func (test *ComposerUploadServiceTest) uploads() *ComposerUploadService {
	return ComposerTestSetup{}.Uploads(test.behaviors)
}

func (test *ComposerUploadServiceTest) megabytes(count int64) int64 {
	return count * 1024 * 1024
}

func (test *ComposerUploadServiceTest) choose(uploads *ComposerUploadService, picked UploadPicked) {
	BrowserFakes{}.Answer("files", "pick", nil)
	BrowserFakes{}.Answer("files", "upload", "upload-1")
	BrowserFakes{}.Answer("files", "release", nil)
	uploads.Choose(picked.Place)
	uploads.Take(picked.Place, FilePicked{Id: picked.FileId, Name: picked.FileName, Media: picked.MediaType, Size: float64(picked.Size), Sha256: picked.Sha256})
}

func (test *ComposerUploadServiceTest) TestPickCreatesTheUpload() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "plan.pdf", MediaType: "application/pdf", Size: test.megabytes(2), Sha256: "abc"})
	Assert.Equals("uploading", uploads.Items[0].State)
	Assert.Equals("att-plan.pdf", uploads.Items[0].AttachmentId)
	Assert.Equals("2.0 MB", uploads.Items[0].SizeText)
	Assert.Equals("Uploading plan.pdf", uploads.Items[0].UploadingLabel)
	Assert.Equals("Retry plan.pdf", uploads.Items[0].RetryLabel)
	Assert.Equals("Remove plan.pdf", uploads.Items[0].RemoveLabel)
}

func (test *ComposerUploadServiceTest) TestPickRefusesAFileOverTheFileLimit() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "video.mov", Size: test.megabytes(26)})
	Assert.Equals("refused", uploads.Items[0].State)
	Assert.Equals("fileTooLarge", uploads.Items[0].Problem)
}

func (test *ComposerUploadServiceTest) TestPickRefusesAFileOverTheMessageLimit() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "a.pdf", Size: test.megabytes(20)})
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "b.pdf", Size: test.megabytes(20)})
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "c.pdf", Size: test.megabytes(20)})
	Assert.Equals("messageTooLarge", uploads.Items[2].Problem)
	Assert.Equals("40.0 MB of 50.0 MB used", uploads.UsedText(""))
}

func (test *ComposerUploadServiceTest) TestPickMarksAFailedCreate() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "broken.pdf", Size: 10})
	Assert.Equals("failed", uploads.Items[0].State)
	Assert.Equals(1, uploads.CountInState("", "failed"))
}

func (test *ComposerUploadServiceTest) TestCompleteMakesTheFileReady() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "plan.pdf", Size: 10})
	uploads.Finish("", UploadFinished{Id: "f1", Status: 200})
	Assert.Equals("ready", uploads.Items[0].State)
	Assert.Equals([]string{"att-plan.pdf"}, uploads.AttachmentIds(""))
}

func (test *ComposerUploadServiceTest) TestAttachmentIdsLeaveOutUnfinishedFiles() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "plan.pdf", Size: 10})
	Assert.Equals(0, len(uploads.AttachmentIds("")))
}

func (test *ComposerUploadServiceTest) TestRetryCreatesTheUploadAgain() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "plan.pdf", Size: 10})
	uploads.Items[0].State = "failed"
	uploads.Retry("", "plan.pdf")
	Assert.Equals(1, len(uploads.Items))
	Assert.Equals("uploading", uploads.Items[0].State)
}

func (test *ComposerUploadServiceTest) TestRemoveDropsTheFile() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "plan.pdf", Size: 10})
	uploads.Remove("", "plan.pdf")
	Assert.Equals(0, len(uploads.Items))
}

func (test *ComposerUploadServiceTest) TestClearDropsEveryFile() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "plan.pdf", Size: 10})
	uploads.Clear("")
	Assert.Equals("0.0 MB of 50.0 MB used", uploads.UsedText(""))
}

func (test *ComposerUploadServiceTest) picked(fileName string) *ComposerUploadService {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f-" + fileName, FileName: fileName, Size: 10})
	return uploads
}

func (test *ComposerUploadServiceTest) pickedEach(fileNames []string) *ComposerUploadService {
	uploads := test.uploads()
	for _, name := range fileNames {
		test.choose(uploads, UploadPicked{FileId: name, FileName: name, Size: 1})
	}
	return uploads
}

func (test *ComposerUploadServiceTest) TestPickKeepsTheFileIdAndThePathOfTheSignedLink() {
	item := test.picked("plan.pdf").Items[0]
	Assert.Equals("f-plan.pdf", item.FileId)
	Assert.Equals("/blobs/d1/plan.pdf?signature=x", item.UploadPath)
}

func (test *ComposerUploadServiceTest) TestPickSendsAnUnknownTypeAsOctetStream() {
	Assert.Equals("application/octet-stream", test.picked("plan").Items[0].MediaType)
}

func (test *ComposerUploadServiceTest) TestPickRefusesAnEleventhFile() {
	uploads := test.pickedEach([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"})
	Assert.Equals("", uploads.Items[9].Problem)
	Assert.Equals("tooManyFiles", uploads.Items[10].Problem)
}

func (test *ComposerUploadServiceTest) TestAFileTheServiceFindsTooLargeIsRefused() {
	item := test.picked("large.pdf").Items[0]
	Assert.Equals("refused", item.State)
	Assert.Equals("serverTooLarge", item.Problem)
}

func (test *ComposerUploadServiceTest) TestAFileTheServiceDoesNotAcceptIsRefused() {
	item := test.picked("odd.pdf").Items[0]
	Assert.Equals("refused", item.State)
	Assert.Equals("notAccepted", item.Problem)
}

func (test *ComposerUploadServiceTest) TestCompleteRefusesABlockedFile() {
	uploads := test.picked("page.html")
	uploads.Finish("", UploadFinished{Id: "f-page.html", Status: 200})
	Assert.Equals("refused", uploads.Items[0].State)
	Assert.Equals("blocked", uploads.Items[0].Problem)
	Assert.Equals(0, len(uploads.AttachmentIds("")))
}

func (test *ComposerUploadServiceTest) TestFailMarksTheFile() {
	uploads := test.picked("plan.pdf")
	uploads.Finish("", UploadFinished{Id: "f-plan.pdf", Status: 500})
	Assert.Equals("failed", uploads.Items[0].State)
}

func (test *ComposerUploadServiceTest) TestAnUnfinishedUploadIsFoundByItsFile() {
	uploads := test.picked("plan.pdf")
	uploads.Finish("", UploadFinished{Id: "gone", Status: 500})
	Assert.Equals("uploading", uploads.Items[0].State)
	uploads.Finish("", UploadFinished{Id: "f-plan.pdf", Status: 500})
	Assert.Equals("failed", uploads.Items[0].State)
}

func (test *ComposerUploadServiceTest) TestASmallFileShowsItsSizeInKilobytes() {
	Assert.Equals("1 KB", test.picked("plan.pdf").Items[0].SizeText)
}

func (test *ComposerUploadServiceTest) TestEachPlaceHasItsOwnListAndLimits() {
	uploads := test.pickedEach([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"})
	test.choose(uploads, UploadPicked{FileId: "r1", FileName: "reply.pdf", Size: 10, Place: "thread"})
	Assert.Equals(1, len(uploads.In("thread")))
	Assert.Equals("", uploads.In("thread")[0].Problem)
	Assert.Equals(10, len(uploads.In("")))
}

func (test *ComposerUploadServiceTest) TestARefusedFileSaysWhy() {
	uploads := test.uploads()
	test.choose(uploads, UploadPicked{FileId: "f1", FileName: "video.mov", Size: test.megabytes(26)})
	Assert.Equals("video.mov is 26.0 MB. Files can be up to 25 MB.", uploads.In("")[0].ProblemText)
}

func (test *ComposerUploadServiceTest) TestAFailedFileSaysWhy() {
	Assert.Equals("broken.pdf did not finish uploading.", test.picked("broken.pdf").In("")[0].ProblemText)
}

func (test *ComposerUploadServiceTest) TestAFileChosenForAPlaceIsTakenThere() {
	BrowserFakes{}.Answer("files", "pick", nil)
	uploads := test.uploads()
	uploads.Choose("thread")
	uploads.Take("thread", FilePicked{Id: "f1", Name: "plan.pdf", Media: "application/pdf", Size: 10, Sha256: "abc"})
	Assert.Equals(1, len(uploads.In("thread")))
}

func (test *ComposerUploadServiceTest) TestAFileTheStoreRefusedIsFailed() {
	uploads := test.picked("plan.pdf")
	uploads.Finish("", UploadFinished{Id: "f-plan.pdf", Status: 500})
	Assert.Equals(1, uploads.CountInState("", "failed"))
}

func (test *ComposerUploadServiceTest) TestADiscardedFileLeavesItsPlace() {
	BrowserFakes{}.Answer("files", "release", nil)
	uploads := test.picked("plan.pdf")
	uploads.Discard("", "plan.pdf")
	Assert.Equals(0, len(uploads.In("")))
}

func (test *ComposerUploadServiceTest) TestAnEmptyMessageCannotBeSent() {
	Assert.Equals("emptyMessage", test.uploads().Blocker("", " "))
}

func (test *ComposerUploadServiceTest) TestAFailedDownloadSaysWhatToDo() {
	Assert.Equals("We could not get the file. Try again.", (&ConversationRequestService{}).DownloadFailedText())
}

func (test *ComposerUploadServiceTest) TestSendingAnUnknownFileChangesNothing() {
	uploads := test.picked("plan.pdf")
	uploads.Send("", "other.pdf")
	Assert.Equals(1, len(uploads.In("")))
}
