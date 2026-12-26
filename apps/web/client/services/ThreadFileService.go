// @Service
type ThreadFileService struct {
	Uploads     []UploadItem
	UploadsUsed string
	ProblemText string
	DownloadId  string
	DownloadUrl string
	// @Needs
	uploads *ComposerUploadService
	// @Needs
	problems *ComposerProblemService
	// @Needs
	requests                  *ConversationRequestService
	applicationEventPublisher ApplicationEventPublisher
}

func (files *ThreadFileService) Attach() {
	files.ProblemText = files.problems.Text(files.uploads.Choose(files.uploads.threadPlace()))
}

// @OnEvent
func (files *ThreadFileService) FileChosen(picked FilePicked) {
	files.uploads.Take(files.uploads.threadPlace(), picked)
	files.showUploads()
	files.announceUploads()
}

// @OnEvent
func (files *ThreadFileService) Uploaded(finished UploadFinished) {
	files.uploads.Finish(files.uploads.threadPlace(), finished)
	files.showUploads()
	files.announceUploads()
}

// @OnEvent
func (files *ThreadFileService) CallFailed(failed BrowserCallFailed) {
	files.showCallProblem(failed.Api)
}

func (files *ThreadFileService) RetryUpload(fileName string) {
	files.uploads.Retry(files.uploads.threadPlace(), fileName)
	files.uploads.Send(files.uploads.threadPlace(), fileName)
	files.showUploads()
}

func (files *ThreadFileService) RemoveUpload(fileName string) {
	files.uploads.Discard(files.uploads.threadPlace(), fileName)
	files.showUploads()
}

func (files *ThreadFileService) Download(attachmentId string) {
	download, failure := files.requests.Attachment(attachmentId)
	files.keepDownload(attachmentId, download, failure)
}

func (files *ThreadFileService) AllowsReply(body string) bool {
	files.ProblemText = files.problems.Text(files.uploads.Blocker(files.uploads.threadPlace(), body))
	return files.ProblemText == ""
}

func (files *ThreadFileService) AttachmentIds() []string {
	return files.uploads.AttachmentIds(files.uploads.threadPlace())
}

func (files *ThreadFileService) Clear() {
	files.uploads.Clear(files.uploads.threadPlace())
	files.showUploads()
}

func (files *ThreadFileService) Reset() {
	files.ProblemText = ""
	files.DownloadId = ""
	files.DownloadUrl = ""
	files.Clear()
}

func (files *ThreadFileService) showCallProblem(api string) {
	if api != "files" || files.uploads.Asked != files.uploads.threadPlace() {
		return
	}
	files.ProblemText = files.problems.Text(files.uploads.attachFailed())
}

func (files *ThreadFileService) keepDownload(attachmentId string, download MessageDownload, failure error) {
	if failure != nil {
		files.ProblemText = files.requests.DownloadFailedText()
		return
	}
	files.DownloadId = attachmentId
	files.DownloadUrl = download.Url
}

func (files *ThreadFileService) showUploads() {
	files.Uploads = files.uploads.In(files.uploads.threadPlace())
	files.UploadsUsed = files.uploads.UsedText(files.uploads.threadPlace())
}

func (files *ThreadFileService) announceUploads() {
	files.applicationEventPublisher.PublishEvent(ComposerRefreshed{Source: "thread"}, true)
}
