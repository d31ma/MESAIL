import (
	"cmp"
	"net/url"
	"slices"
	"strconv"
)

// @Service
type ComposerUploadService struct {
	Items []UploadItem
	// @Needs
	attachments *AttachmentsClient
	// @Needs
	auth *ComposerAuthService
}

func (uploads *ComposerUploadService) Pick(picked UploadPicked) {
	uploads.Items = uploads.withoutFile(picked.FileName)
	item := uploads.checked(picked)
	uploads.Items = append(uploads.Items, item)
	uploads.keep(uploads.createdUnlessRefused(item))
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

func (uploads *ComposerUploadService) Named(fileName string) UploadItem {
	return uploads.find(fileName)
}

func (uploads *ComposerUploadService) Retry(fileName string) {
	item := uploads.find(fileName)
	uploads.Pick(UploadPicked{FileId: item.FileId, FileName: item.FileName, MediaType: item.MediaType, Size: item.Size, Sha256: item.Sha256})
}

func (uploads *ComposerUploadService) Remove(fileName string) {
	uploads.Items = uploads.withoutFile(fileName)
}

func (uploads *ComposerUploadService) Clear() {
	uploads.Items = []UploadItem{}
}

func (uploads *ComposerUploadService) AttachmentIds() []string {
	return uploads.idsOf(uploads.Items)
}

func (uploads *ComposerUploadService) CountInState(state string) int {
	return uploads.countState(state)
}

func (uploads *ComposerUploadService) UsedText() string {
	return uploads.megabytes(uploads.usedBytes()) + " of " + uploads.megabytes(uploads.messageLimit()) + " used"
}

func (uploads *ComposerUploadService) itemOf(picked UploadPicked) UploadItem {
	return UploadItem{FileId: picked.FileId, FileName: picked.FileName, MediaType: cmp.Or(picked.MediaType, uploads.unknownType()), Size: picked.Size, Sha256: picked.Sha256, SizeText: uploads.sizeText(picked.Size), State: uploads.stateUploading(), UploadingLabel: "Uploading " + picked.FileName, RetryLabel: "Retry " + picked.FileName, RemoveLabel: "Remove " + picked.FileName}
}

func (uploads *ComposerUploadService) limitProblem(size int64, used int64) string {
	switch {
	case uploads.accepted() >= uploads.mostFiles():
		return "tooManyFiles"
	case size > uploads.fileLimit():
		return "fileTooLarge"
	case used+size > uploads.messageLimit():
		return "messageTooLarge"
	}
	return ""
}

func (uploads *ComposerUploadService) checked(picked UploadPicked) UploadItem {
	item := uploads.itemOf(picked)
	item.Problem = uploads.limitProblem(picked.Size, uploads.usedBytes())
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
	index := uploads.indexOfName(changed.FileName)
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
	return map[int]string{400: "notAccepted", 413: "serverTooLarge"}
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

func (uploads *ComposerUploadService) withoutFile(fileName string) []UploadItem {
	return slices.DeleteFunc(slices.Clone(uploads.Items), func(item UploadItem) bool {
		return item.FileName == fileName
	})
}

func (uploads *ComposerUploadService) find(fileName string) UploadItem {
	return uploads.itemAt(uploads.indexOfName(fileName))
}

func (uploads *ComposerUploadService) indexOfName(fileName string) int {
	return slices.IndexFunc(uploads.Items, func(item UploadItem) bool {
		return item.FileName == fileName
	})
}

func (uploads *ComposerUploadService) indexOfFile(fileId string) int {
	return slices.IndexFunc(uploads.Items, func(item UploadItem) bool {
		return item.FileId == fileId
	})
}

func (uploads *ComposerUploadService) accepted() int {
	return len(uploads.Items) - uploads.countState(uploads.stateRefused())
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

func (uploads *ComposerUploadService) countState(state string) int {
	count := 0
	for _, item := range uploads.Items {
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

func (uploads *ComposerUploadService) usedBytes() int64 {
	used := int64(0)
	for _, item := range uploads.Items {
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
