// @Test(ThreadTestSetup, {"partition":"tests"})
type ThreadServiceTest struct {
	behaviors *BehaviorContext
}

func (test *ThreadServiceTest) remote(expiresAtMs float64, sessionKey string) *ThreadRemoteService {
	BrowserFakes{}.Answer("clock", "now", 1000)
	BrowserFakes{}.Answer("secureRandom", "uuid", "uuid-1")
	tokens := &SessionTokenService{identity: NewIdentityClientWith(test.behaviors), key: sessionKey, tokens: SessionTokens{AccessToken: "access-1", ExpiresAtMs: expiresAtMs}}
	accounts := &SessionAccountService{}
	accounts.Apply(Session{Me: Me{Username: "ana", MemberId: "m-1", DomainId: "example.com", DisplayName: "Ana Ruiz", PrimaryAddress: "ana@example.com", Roles: []string{}}, Domains: []DomainChoice{{DomainId: "example.com", Default: true}}})
	session := &SessionService{tokens: tokens, accounts: accounts, problems: &SessionProblemService{}, Step: "signedIn"}
	return &ThreadRemoteService{client: NewThreadClientWith(test.behaviors), session: session, accounts: accounts}
}

func (test *ThreadServiceTest) rows() *ThreadRowService {
	BrowserFakes{}.Answer("clock", "timeZone", "UTC")
	return &ThreadRowService{times: &ConversationTimeService{}, reactions: &ConversationReactionService{}}
}

func (test *ThreadServiceTest) threadWith(remote *ThreadRemoteService) *ThreadService {
	shell := &ShellService{accounts: &SessionAccountService{}}
	shell.Start()
	return &ThreadService{shell: shell, announce: &ShellAnnounceService{}, remote: remote, rows: test.rows(), uploads: test.uploads(remote), problems: &ComposerProblemService{}, requests: test.requests(remote)}
}

func (test *ThreadServiceTest) thread() *ThreadService {
	return test.threadWith(test.remote(3600000, "key-1"))
}

func (test *ThreadServiceTest) opened(rootId string) *ThreadService {
	thread := test.thread()
	thread.OpenMessage("conv-1", rootId)
	return thread
}

func (test *ThreadServiceTest) sent(text string) *ThreadService {
	thread := test.opened("root-1")
	thread.ReplyWith(text, false)
	return thread
}

func (test *ThreadServiceTest) replyIds(thread *ThreadService) []string {
	ids := []string{}
	for _, row := range thread.Replies {
		ids = append(ids, row.MessageId)
	}
	return ids
}

func (test *ThreadServiceTest) TestOpenMessageOpensTheThreadColumn() {
	thread := test.opened("root-1")
	Assert.IsTrue(thread.shell.ThreadOpen)
	Assert.Equals("thread", thread.shell.Pane)
	Assert.Equals("root-1", thread.RootId)
	Assert.Equals("conv-1", thread.ConversationId)
}

func (test *ThreadServiceTest) TestOpenMessageShowsRepliesOldestFirst() {
	thread := test.opened("root-1")
	Assert.Equals("ready", thread.Status)
	Assert.Equals([]string{"reply-2", "reply-3"}, test.replyIds(thread))
	Assert.Equals("c-2", thread.NextCursor)
}

func (test *ThreadServiceTest) TestOpenMessageShowsTheRootFirstInTheTimeline() {
	thread := test.opened("root-1")
	Assert.Equals(3, len(thread.Timeline))
	Assert.Equals("root-1", thread.Timeline[0].MessageId)
	Assert.IsTrue(thread.Timeline[0].IsRoot)
	Assert.IsTrue(!thread.Timeline[1].IsRoot)
}

func (test *ThreadServiceTest) TestOpenMessageShowsTheRootFromItsOwnCall() {
	thread := test.opened("root-1")
	Assert.IsTrue(thread.HasRoot)
	Assert.Equals("Ana Ruiz", thread.Root.AuthorName)
	Assert.Equals("09:12", thread.Root.Time)
}

func (test *ThreadServiceTest) TestOpenMessageCountsRepliesFromTheRoot() {
	Assert.Equals("3 replies", test.opened("root-1").RepliesLabel)
}

func (test *ThreadServiceTest) TestShowOlderAddsOlderRepliesFirst() {
	thread := test.opened("root-1")
	thread.ShowOlder()
	Assert.Equals([]string{"reply-1", "reply-2", "reply-3"}, test.replyIds(thread))
	Assert.Equals("", thread.NextCursor)
	Assert.IsTrue(!thread.LoadingOlder)
}

func (test *ThreadServiceTest) TestOpenMessageFailsWhenTheRootDoesNotLoad() {
	Assert.Equals("error", test.opened("root-2").Status)
}

func (test *ThreadServiceTest) TestARemovedRootSaysItIsGone() {
	thread := test.opened("root-1")
	thread.applyPage(MessagePage{}, &BehaviorError{Status: 404})
	Assert.Equals("gone", thread.Status)
}

func (test *ThreadServiceTest) TestOpenMessageFailureShowsTheErrorState() {
	thread := test.opened("broken")
	Assert.Equals("error", thread.Status)
	Assert.Equals(0, len(thread.Replies))
}

func (test *ThreadServiceTest) TestOpenMessageAfterTheSessionEndedShowsTheSessionState() {
	thread := test.threadWith(test.remote(0, "ended"))
	thread.OpenMessage("conv-1", "root-1")
	Assert.Equals("session", thread.Status)
}

func (test *ThreadServiceTest) TestReloadLoadsAgain() {
	thread := test.opened("root-1")
	thread.Replies = []ThreadRow{}
	thread.Reload()
	Assert.Equals("ready", thread.Status)
	Assert.Equals(2, len(thread.Replies))
}

func (test *ThreadServiceTest) TestCloseClosesTheColumnAndForgetsTheThread() {
	thread := test.opened("root-1")
	thread.Close()
	Assert.IsTrue(!thread.shell.ThreadOpen)
	Assert.Equals("main", thread.shell.Pane)
	Assert.Equals("", thread.RootId)
	Assert.Equals("", thread.Status)
	Assert.Equals(0, len(thread.Replies))
}

func (test *ThreadServiceTest) TestRefreshLoadsTheOpenThreadAgain() {
	thread := test.opened("root-1")
	thread.Replies = []ThreadRow{}
	thread.Refresh(ThreadRefreshRequested{ConversationId: "conv-1"})
	Assert.Equals(2, len(thread.Replies))
}

func (test *ThreadServiceTest) TestRefreshIgnoresAnotherConversation() {
	thread := test.opened("root-1")
	thread.Replies = []ThreadRow{}
	thread.Refresh(ThreadRefreshRequested{ConversationId: "conv-2"})
	Assert.Equals(0, len(thread.Replies))
}

func (test *ThreadServiceTest) TestRefreshDoesNothingWhenClosed() {
	thread := test.thread()
	thread.Refresh(ThreadRefreshRequested{ConversationId: "conv-1"})
	Assert.Equals("", thread.Status)
}

func (test *ThreadServiceTest) TestShownLoadsTheOpenThreadAgain() {
	thread := test.opened("root-1")
	thread.Replies = []ThreadRow{}
	thread.Shown(VisibilityChanged{Visible: true})
	Assert.Equals(2, len(thread.Replies))
}

func (test *ThreadServiceTest) TestShownIgnoresAHiddenPage() {
	thread := test.thread()
	thread.Shown(VisibilityChanged{Visible: false})
	Assert.Equals("", thread.Status)
}

func (test *ThreadServiceTest) TestDomainChangeClosesTheThread() {
	thread := test.opened("root-1")
	thread.DomainChanged(SessionDomainChanged{DomainId: "example.org"})
	Assert.IsTrue(!thread.shell.ThreadOpen)
	Assert.Equals("", thread.RootId)
	Assert.Equals(0, len(thread.Replies))
}

func (test *ThreadServiceTest) TestReplyWithAnEmptyDraftSendsNothing() {
	thread := test.opened("root-1")
	thread.ReplyWith("   ", true)
	Assert.Equals("", thread.SendStatus)
	Assert.Equals(2, len(thread.Replies))
}

func (test *ThreadServiceTest) TestReplyWhileSendingSendsNothingMore() {
	thread := test.opened("root-1")
	thread.SendStatus = "sending"
	thread.ReplyWith("More", false)
	Assert.Equals(2, len(thread.Replies))
}

func (test *ThreadServiceTest) TestReplyWithSendsAThreadReply() {
	thread := test.sent("  Thanks  ")
	Assert.Equals([]string{"reply-2", "reply-3", "msg-uuid-1"}, test.replyIds(thread))
	Assert.Equals("Thanks", thread.Replies[2].Body)
	Assert.Equals("", thread.SendStatus)
	Assert.Equals("", thread.FailedDraft)
	Assert.Equals("Reply sent", thread.announce.Message)
}

func (test *ThreadServiceTest) TestReplyAsksForAThreadReply() {
	request := test.sent("offline").replyRequest()
	Assert.Equals("uuid-1", request.ClientMessageId)
	Assert.Equals("conv-1", request.ConversationId)
	Assert.Equals("root-1", request.ThreadRootId)
	Assert.Equals("offline", request.Body)
	Assert.Equals(0, len(request.AttachmentIds))
}

func (test *ThreadServiceTest) TestReplyAlsoSendsToTheConversationWhenTicked() {
	thread := test.opened("root-1")
	thread.ReplyWith("offline", true)
	Assert.IsTrue(thread.replyRequest().AlsoToConversation)
	Assert.IsTrue(thread.AlsoToConversation)
}

func (test *ThreadServiceTest) TestReplyStaysInTheThreadByDefault() {
	Assert.IsTrue(!test.sent("offline").replyRequest().AlsoToConversation)
}

func (test *ThreadServiceTest) TestSendResetsAlsoToConversation() {
	thread := test.opened("root-1")
	thread.ReplyWith("Thanks", true)
	Assert.IsTrue(!thread.AlsoToConversation)
	Assert.Equals("msg-uuid-1", thread.Replies[2].MessageId)
}

func (test *ThreadServiceTest) TestSendFailureKeepsTheDraft() {
	thread := test.sent("offline")
	Assert.Equals("failed", thread.SendStatus)
	Assert.Equals("offline", thread.FailedDraft)
	Assert.Equals("offline", thread.Pending.Body)
	Assert.Equals("Ana Ruiz", thread.Pending.AuthorName)
	Assert.Equals("Reply not sent", thread.announce.Message)
}

func (test *ThreadServiceTest) TestRetryKeepsTheSameClientMessageId() {
	thread := test.sent("offline")
	BrowserFakes{}.Answer("secureRandom", "uuid", "uuid-2")
	thread.Retry()
	Assert.Equals("failed", thread.SendStatus)
	Assert.Equals("uuid-1", thread.replyRequest().ClientMessageId)
}

func (test *ThreadServiceTest) TestSendAgainAfterFailureKeepsTheSameClientMessageId() {
	thread := test.sent("offline")
	BrowserFakes{}.Answer("secureRandom", "uuid", "uuid-2")
	thread.ReplyWith("offline", false)
	Assert.Equals("uuid-1", thread.replyRequest().ClientMessageId)
}

func (test *ThreadServiceTest) TestRetryDoesNothingUnlessFailed() {
	thread := test.opened("root-1")
	thread.Retry()
	Assert.Equals("", thread.SendStatus)
}

func (test *ThreadServiceTest) TestReplyWithNewTextAfterFailureStartsANewReply() {
	thread := test.sent("offline")
	BrowserFakes{}.Answer("secureRandom", "uuid", "uuid-2")
	thread.ReplyWith("Something else", false)
	Assert.Equals("msg-uuid-2", thread.Replies[2].MessageId)
}

func (test *ThreadServiceTest) TestSendAfterTheSessionEndedShowsTheSessionMessage() {
	thread := test.sent("offline")
	thread.finish(ThreadSendResult{}, &BehaviorError{Status: 401})
	Assert.Equals("session", thread.SendStatus)
	Assert.Equals("offline", thread.FailedDraft)
	Assert.Equals("Reply not sent", thread.announce.Message)
}

func (test *ThreadServiceTest) attached(fileName string) *ThreadService {
	thread := test.opened("root-1")
	BrowserFakes{}.Answer("files", "pick", nil)
	BrowserFakes{}.Answer("files", "upload", "upload-1")
	BrowserFakes{}.Answer("files", "release", nil)
	thread.Attach()
	thread.FileChosen(FilePicked{Id: "f1", Name: fileName, Size: 10})
	return thread
}

func (test *ThreadServiceTest) TestAPickedFileIsListedInTheThreadOnly() {
	thread := test.attached("plan.pdf")
	Assert.Equals("plan.pdf", thread.Uploads[0].FileName)
	Assert.Equals(0, len(thread.uploads.In("")))
}

func (test *ThreadServiceTest) TestAPickForTheComposerDoesNotReachTheThread() {
	thread := test.opened("root-1")
	thread.FileChosen(FilePicked{Id: "f1", Name: "plan.pdf", Size: 10})
	Assert.Equals(0, len(thread.Uploads))
}

func (test *ThreadServiceTest) TestAReplyWaitsForItsFiles() {
	thread := test.attached("plan.pdf")
	thread.ReplyWith("Here it is", false)
	Assert.Equals("Wait until every file finishes uploading, then send again.", thread.ProblemText)
	Assert.Equals(2, len(thread.Replies))
}

func (test *ThreadServiceTest) TestAReplyCarriesAReadyFileWithoutText() {
	thread := test.attached("plan.pdf")
	thread.Uploaded(UploadFinished{Id: "f1", Status: 200})
	thread.ReplyWith("", false)
	Assert.Equals("att-plan.pdf", thread.Replies[2].Attachments[0].AttachmentId)
	Assert.Equals(0, len(thread.Uploads))
}

func (test *ThreadServiceTest) TestARemovedFileLeavesTheThread() {
	thread := test.attached("plan.pdf")
	thread.RemoveUpload("plan.pdf")
	Assert.Equals(0, len(thread.Uploads))
}

func (test *ThreadServiceTest) TestAnotherThreadStartsWithoutFiles() {
	thread := test.attached("plan.pdf")
	thread.OpenMessage("conv-1", "root-2")
	Assert.Equals(0, len(thread.Uploads))
}

func (test *ThreadServiceTest) TestTheTypedReplyIsKept() {
	thread := test.opened("root-1")
	thread.KeepDraft("half a reply")
	Assert.Equals("half a reply", thread.FailedDraft)
}

func (test *ThreadServiceTest) requests(remote *ThreadRemoteService) *ConversationRequestService {
	token := &ConversationTokenService{session: remote.session, accounts: remote.accounts}
	return &ConversationRequestService{attachments: NewAttachmentsClientWith(test.behaviors), token: token}
}

func (test *ThreadServiceTest) uploads(remote *ThreadRemoteService) *ComposerUploadService {
	auth := &ComposerAuthService{session: remote.session, accounts: remote.accounts}
	return &ComposerUploadService{attachments: NewAttachmentsClientWith(test.behaviors), auth: auth, files: Files{}}
}

func (test *ThreadServiceTest) TestAFileOfAReplyCanBeDownloaded() {
	thread := test.opened("root-1")
	thread.Download("a1")
	Assert.Equals("a1", thread.DownloadId)
	Assert.Equals("http://127.0.0.1/blobs/a1", thread.DownloadUrl)
}

func (test *ThreadServiceTest) TestAChooserThatDoesNotOpenInTheThreadShowsAProblem() {
	BrowserFakes{}.Answer("files", "pick", nil)
	thread := test.opened("root-1")
	thread.Attach()
	thread.CallFailed(BrowserCallFailed{Api: "files", Call: "pick"})
	Assert.IsTrue(thread.ProblemText != "")
}

func (test *ThreadServiceTest) TestARetriedFileStaysInTheReply() {
	thread := test.attached("plan.pdf")
	thread.RetryUpload("plan.pdf")
	Assert.Equals("plan.pdf", thread.Uploads[0].FileName)
}
