import (
	"cmp"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// @Service
type ComposerUploadService struct {
	Items []UploadItem
	Asked string
	// @Needs
	attachments *AttachmentsClient
	// @Needs
	auth *ComposerAuthService
	// @Needs
	files Files
}

func (uploads *ComposerUploadService) Pick(picked UploadPicked) {
	uploads.Items = uploads.withoutFile(picked.Place, picked.FileName)
	item := uploads.checked(picked)
	uploads.Items = append(uploads.Items, item)
	uploads.keep(uploads.createdUnlessRefused(item))
}

func (uploads *ComposerUploadService) Choose(place string) string {
	uploads.Asked = place
	return uploads.chooserProblem(uploads.files.Pick("", true))
}

func (uploads *ComposerUploadService) Take(place string, picked FilePicked) {
	uploads.takeWhenAsked(UploadPicked{FileId: picked.Id, FileName: picked.Name, MediaType: picked.Media, Size: int64(picked.Size), Sha256: picked.Sha256, Place: place})
}

func (uploads *ComposerUploadService) Send(place string, fileName string) {
	uploads.sendWhenWaiting(uploads.find(place, fileName))
}

func (uploads *ComposerUploadService) Finish(place string, finished UploadFinished) {
	uploads.finishBytes(uploads.ofFileIn(place, finished.Id), int(finished.Status))
}

func (uploads *ComposerUploadService) Discard(place string, fileName string) {
	uploads.release(uploads.find(place, fileName).FileId)
	uploads.Remove(place, fileName)
}

func (uploads *ComposerUploadService) In(place string) []UploadItem {
	return uploads.describedEach(uploads.ofPlace(place))
}

func (uploads *ComposerUploadService) Blocker(place string, body string) string {
	return cmp.Or(uploads.needsContent(place, body), uploads.needsFinished(place), uploads.needsWorking(place))
}

func (uploads *ComposerUploadService) Complete(attachmentId string) {
	authorization, failure := uploads.auth.Authorization()
	completed, failure := uploads.completeUnlessFailed(authorization, attachmentId, failure)
	uploads.Items = uploads.withState(attachmentId, uploads.stateAfter(completed, failure), uploads.problemAfter(completed))
}

func (uploads *ComposerUploadService) Fail(attachmentId string) {
	uploads.Items = uploads.withState(attachmentId, uploads.stateFailed(), "")
}

func (uploads *ComposerUploadService) OfFile(fileId string) UploadItem {
	return uploads.itemAt(uploads.indexOfFile(fileId))
}

func (uploads *ComposerUploadService) Retry(place string, fileName string) {
	item := uploads.find(place, fileName)
	uploads.Pick(UploadPicked{FileId: item.FileId, FileName: item.FileName, MediaType: item.MediaType, Size: item.Size, Sha256: item.Sha256, Place: item.Place})
}

func (uploads *ComposerUploadService) Remove(place string, fileName string) {
	uploads.Items = uploads.withoutFile(place, fileName)
}

func (uploads *ComposerUploadService) Clear(place string) {
	uploads.Items = slices.DeleteFunc(slices.Clone(uploads.Items), func(item UploadItem) bool {
		return item.Place == place
	})
}

func (uploads *ComposerUploadService) AttachmentIds(place string) []string {
	return uploads.idsOf(uploads.ofPlace(place))
}

func (uploads *ComposerUploadService) CountInState(place string, state string) int {
	return uploads.countState(place, state)
}

func (uploads *ComposerUploadService) UsedText(place string) string {
	return uploads.megabytes(uploads.usedBytes(place)) + " of " + uploads.megabytes(uploads.messageLimit()) + " used"
}

func (uploads *ComposerUploadService) itemOf(picked UploadPicked) UploadItem {
	return UploadItem{Place: picked.Place, FileId: picked.FileId, FileName: picked.FileName, MediaType: cmp.Or(picked.MediaType, uploads.unknownType()), Size: picked.Size, Sha256: picked.Sha256, SizeText: uploads.sizeText(picked.Size), State: uploads.stateUploading(), UploadingLabel: "Uploading " + picked.FileName, RetryLabel: "Retry " + picked.FileName, RemoveLabel: "Remove " + picked.FileName}
}

func (uploads *ComposerUploadService) limitProblem(place string, size int64) string {
	switch {
	case uploads.accepted(place) >= uploads.mostFiles():
		return uploads.tooManyFilesProblem()
	case size > uploads.fileLimit():
		return uploads.fileTooLargeProblem()
	case uploads.usedBytes(place)+size > uploads.messageLimit():
		return uploads.messageTooLargeProblem()
	}
	return ""
}

func (uploads *ComposerUploadService) checked(picked UploadPicked) UploadItem {
	item := uploads.itemOf(picked)
	item.Problem = uploads.limitProblem(picked.Place, picked.Size)
	item.State = uploads.stateOfCheck(item.Problem)
	return item
}

func (uploads *ComposerUploadService) stateOfCheck(problem string) string {
	if problem != "" {
		return uploads.stateRefused()
	}
	return uploads.stateUploading()
}

func (uploads *ComposerUploadService) keep(changed UploadItem) {
	index := uploads.indexOfName(changed.Place, changed.FileName)
	if index < 0 {
		return
	}
	uploads.Items[index] = changed
}

func (uploads *ComposerUploadService) createdUnlessRefused(item UploadItem) UploadItem {
	if item.Problem != "" {
		return item
	}
	return uploads.created(item)
}

func (uploads *ComposerUploadService) created(item UploadItem) UploadItem {
	authorization, failure := uploads.auth.Authorization()
	request := UploadCreateRequest{FileName: item.FileName, MediaType: item.MediaType, Size: item.Size, Sha256: item.Sha256}
	upload, failure := uploads.createUnlessFailed(authorization, request, failure)
	item.AttachmentId = upload.AttachmentId
	item.UploadPath = uploads.pathOf(upload.UploadUrl)
	item.Problem = uploads.refusalOf(failure)
	item.State = uploads.stateWhenCreated(failure, item.Problem)
	return item
}

func (uploads *ComposerUploadService) createUnlessFailed(authorization string, request UploadCreateRequest, failure error) (Upload, error) {
	if failure != nil {
		return Upload{}, failure
	}
	return BehaviorsAnswer[Upload](uploads.attachments.Create(authorization, request))
}

func (uploads *ComposerUploadService) completeUnlessFailed(authorization string, attachmentId string, failure error) (UploadComplete, error) {
	if failure != nil {
		return UploadComplete{}, failure
	}
	return BehaviorsAnswer[UploadComplete](uploads.attachments.Complete(authorization, attachmentId))
}

func (uploads *ComposerUploadService) stateWhenCreated(failure error, problem string) string {
	switch {
	case problem != "":
		return uploads.stateRefused()
	case failure != nil:
		return uploads.stateFailed()
	}
	return uploads.stateUploading()
}

func (uploads *ComposerUploadService) stateAfter(completed UploadComplete, failure error) string {
	switch {
	case completed.State == uploads.blocked():
		return uploads.stateRefused()
	case failure != nil:
		return uploads.stateFailed()
	}
	return uploads.stateReady()
}

func (uploads *ComposerUploadService) problemAfter(completed UploadComplete) string {
	if completed.State == uploads.blocked() {
		return uploads.blocked()
	}
	return ""
}

func (uploads *ComposerUploadService) refusalOf(failure error) string {
	if failure == nil {
		return ""
	}
	return uploads.refusals()[BehaviorErrorStatus(failure)]
}

func (uploads *ComposerUploadService) refusals() map[int]string {
	return map[int]string{400: uploads.notAcceptedProblem(), 413: uploads.serverTooLargeProblem()}
}

func (uploads *ComposerUploadService) pathOf(signedLink string) string {
	parsed, failure := url.Parse(signedLink)
	if failure != nil {
		return ""
	}
	return parsed.RequestURI()
}

func (uploads *ComposerUploadService) withState(attachmentId string, state string, problem string) []UploadItem {
	items := []UploadItem{}
	for _, item := range uploads.Items {
		items = append(items, uploads.stateWhenMatching(item, attachmentId, state, problem))
	}
	return items
}

func (uploads *ComposerUploadService) stateWhenMatching(item UploadItem, attachmentId string, state string, problem string) UploadItem {
	if item.AttachmentId != attachmentId {
		return item
	}
	item.State = state
	item.Problem = problem
	return item
}

func (uploads *ComposerUploadService) withoutFile(place string, fileName string) []UploadItem {
	return slices.DeleteFunc(slices.Clone(uploads.Items), uploads.named(place, fileName))
}

func (uploads *ComposerUploadService) find(place string, fileName string) UploadItem {
	return uploads.itemAt(uploads.indexOfName(place, fileName))
}

func (uploads *ComposerUploadService) indexOfName(place string, fileName string) int {
	return slices.IndexFunc(uploads.Items, uploads.named(place, fileName))
}

func (uploads *ComposerUploadService) named(place string, fileName string) func(UploadItem) bool {
	return func(item UploadItem) bool { return item.Place == place && item.FileName == fileName }
}

func (uploads *ComposerUploadService) ofPlace(place string) []UploadItem {
	return slices.DeleteFunc(slices.Clone(uploads.Items), func(item UploadItem) bool {
		return item.Place != place
	})
}

func (uploads *ComposerUploadService) indexOfFile(fileId string) int {
	return slices.IndexFunc(uploads.Items, func(item UploadItem) bool {
		return item.FileId == fileId
	})
}

func (uploads *ComposerUploadService) ofFileIn(place string, fileId string) UploadItem {
	return uploads.itemAt(uploads.indexOfFileIn(place, fileId))
}

func (uploads *ComposerUploadService) indexOfFileIn(place string, fileId string) int {
	wanted := [2]string{place, fileId}
	return slices.IndexFunc(uploads.Items, func(item UploadItem) bool {
		return [2]string{item.Place, item.FileId} == wanted
	})
}

func (uploads *ComposerUploadService) accepted(place string) int {
	return len(uploads.ofPlace(place)) - uploads.countState(place, uploads.stateRefused())
}

func (uploads *ComposerUploadService) itemAt(index int) UploadItem {
	if index < 0 {
		return UploadItem{}
	}
	return uploads.Items[index]
}

func (uploads *ComposerUploadService) idsOf(items []UploadItem) []string {
	ids := []string{}
	for _, item := range items {
		ids = uploads.appendReady(ids, item)
	}
	return ids
}

func (uploads *ComposerUploadService) appendReady(ids []string, item UploadItem) []string {
	if item.State != uploads.stateReady() {
		return ids
	}
	return append(ids, item.AttachmentId)
}

func (uploads *ComposerUploadService) countState(place string, state string) int {
	count := 0
	for _, item := range uploads.ofPlace(place) {
		count += uploads.oneWhen(item.State == state)
	}
	return count
}

func (uploads *ComposerUploadService) oneWhen(wanted bool) int {
	if wanted {
		return 1
	}
	return 0
}

func (uploads *ComposerUploadService) usedBytes(place string) int64 {
	used := int64(0)
	for _, item := range uploads.ofPlace(place) {
		used += item.Size * int64(uploads.oneWhen(item.State != uploads.stateRefused()))
	}
	return used
}

func (uploads *ComposerUploadService) sizeText(size int64) string {
	if size >= uploads.bytesPerMegabyte() {
		return uploads.megabytes(size)
	}
	return strconv.FormatInt((size+uploads.bytesPerKilobyte()-1)/uploads.bytesPerKilobyte(), 10) + " KB"
}

func (uploads *ComposerUploadService) bytesPerKilobyte() int64 {
	return 1024
}

func (uploads *ComposerUploadService) megabytes(size int64) string {
	return strconv.FormatFloat(float64(size)/float64(uploads.bytesPerMegabyte()), 'f', 1, 64) + " MB"
}

func (uploads *ComposerUploadService) mostFiles() int {
	return 10
}

func (uploads *ComposerUploadService) unknownType() string {
	return "application/octet-stream"
}

func (uploads *ComposerUploadService) blocked() string {
	return "blocked"
}

func (uploads *ComposerUploadService) fileLimit() int64 {
	return 25 * uploads.bytesPerMegabyte()
}

func (uploads *ComposerUploadService) messageLimit() int64 {
	return 50 * uploads.bytesPerMegabyte()
}

func (uploads *ComposerUploadService) bytesPerMegabyte() int64 {
	return 1048576
}

func (uploads *ComposerUploadService) stateUploading() string {
	return "uploading"
}

func (uploads *ComposerUploadService) stateFailed() string {
	return "failed"
}

func (uploads *ComposerUploadService) stateReady() string {
	return "ready"
}

func (uploads *ComposerUploadService) stateRefused() string {
	return "refused"
}

func (uploads *ComposerUploadService) takeWhenAsked(picked UploadPicked) {
	if uploads.Asked != picked.Place {
		return
	}
	uploads.Pick(picked)
	uploads.Send(picked.Place, picked.FileName)
}

func (uploads *ComposerUploadService) sendWhenWaiting(item UploadItem) {
	if item.State != uploads.stateUploading() {
		return
	}
	uploads.startBytes(item)
}

func (uploads *ComposerUploadService) startBytes(item UploadItem) {
	_, failure := uploads.files.Upload(item.FileId, "PUT", item.UploadPath, "")
	uploads.failWhen(failure != nil, item.AttachmentId)
}

func (uploads *ComposerUploadService) failWhen(failed bool, attachmentId string) {
	if failed {
		uploads.Fail(attachmentId)
	}
}

func (uploads *ComposerUploadService) finishBytes(item UploadItem, status int) {
	switch {
	case item.FileId == "":
		return
	case status != uploads.storedStatus():
		uploads.Fail(item.AttachmentId)
		return
	}
	uploads.complete(item)
}

func (uploads *ComposerUploadService) complete(item UploadItem) {
	uploads.Complete(item.AttachmentId)
	uploads.releaseWhenReady(uploads.OfFile(item.FileId))
}

func (uploads *ComposerUploadService) releaseWhenReady(item UploadItem) {
	if item.State != uploads.stateReady() {
		return
	}
	uploads.release(item.FileId)
}

func (uploads *ComposerUploadService) release(fileId string) {
	_ = uploads.files.Release(fileId)
}

func (uploads *ComposerUploadService) storedStatus() int {
	return 200
}

func (uploads *ComposerUploadService) chooserProblem(failure error) string {
	if failure != nil {
		return uploads.attachFailed()
	}
	return ""
}

func (uploads *ComposerUploadService) attachFailed() string {
	return "attachFailed"
}

func (uploads *ComposerUploadService) composerPlace() string {
	return ""
}

func (uploads *ComposerUploadService) threadPlace() string {
	return "thread"
}

func (uploads *ComposerUploadService) describedEach(items []UploadItem) []UploadItem {
	described := []UploadItem{}
	for _, item := range items {
		described = append(described, uploads.described(item))
	}
	return described
}

func (uploads *ComposerUploadService) described(item UploadItem) UploadItem {
	item.ProblemText = uploads.sentence(item.FileName, cmp.Or(uploads.endings(item)[item.Problem], uploads.failedEndings()[item.State]))
	return item
}

func (uploads *ComposerUploadService) sentence(fileName string, ending string) string {
	if ending == "" {
		return ""
	}
	return fileName + ending
}

func (uploads *ComposerUploadService) endings(item UploadItem) map[string]string {
	return map[string]string{
		uploads.fileTooLargeProblem():    " is " + item.SizeText + ". Files can be up to 25 MB.",
		uploads.tooManyFilesProblem():    " does not fit: a message can carry at most 10 files.",
		uploads.serverTooLargeProblem():  " is larger than this server accepts.",
		uploads.notAcceptedProblem():     " was not accepted. Check its name and type.",
		uploads.blocked():                " was refused: its content does not match its type.",
		uploads.messageTooLargeProblem(): " does not fit: a message can carry up to 50 MB.",
	}
}

func (uploads *ComposerUploadService) failedEndings() map[string]string {
	return map[string]string{uploads.stateFailed(): " did not finish uploading."}
}

func (uploads *ComposerUploadService) needsContent(place string, body string) string {
	if strings.TrimSpace(body) != "" || len(uploads.AttachmentIds(place)) > 0 {
		return ""
	}
	return "emptyMessage"
}

func (uploads *ComposerUploadService) needsFinished(place string) string {
	if uploads.countState(place, uploads.stateUploading()) == 0 {
		return ""
	}
	return "waitForUploads"
}

func (uploads *ComposerUploadService) needsWorking(place string) string {
	if uploads.countState(place, uploads.stateFailed())+uploads.countState(place, uploads.stateRefused()) == 0 {
		return ""
	}
	return "fixAttachments"
}

func (uploads *ComposerUploadService) fileTooLargeProblem() string {
	return "fileTooLarge"
}

func (uploads *ComposerUploadService) messageTooLargeProblem() string {
	return "messageTooLarge"
}

func (uploads *ComposerUploadService) notAcceptedProblem() string {
	return "notAccepted"
}

func (uploads *ComposerUploadService) serverTooLargeProblem() string {
	return "serverTooLarge"
}

func (uploads *ComposerUploadService) tooManyFilesProblem() string {
	return "tooManyFiles"
}
