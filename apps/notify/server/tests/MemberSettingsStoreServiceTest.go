import (
	"strconv"
	"strings"
)

// @Test(NotifyTestSetup, {"partition":"tests"})
type MemberSettingsStoreServiceTest struct {
	behaviors *BehaviorContext
}

func (test *MemberSettingsStoreServiceTest) TestGetGivesDefaultsForANewMember() {
	record, err := NotifyTestSetup{}.SettingsStore().Get(NotifyTestSetup{}.Domain(), "member-1")
	Assert.IsTrue(err == nil, "get failed")
	Assert.Equals(0, record.EmailSummaryAfterMinutes)
	Assert.Equals(0, len(record.MutedConversationIds))
}

func (test *MemberSettingsStoreServiceTest) TestPutPreferencesThenGet() {
	domainId := NotifyTestSetup{}.Domain()
	store := NotifyTestSetup{}.SettingsStore()
	err := store.PutPreferences(domainId, "member-1", NotifySettings{EmailSummaryAfterMinutes: 30, MutedConversationIds: []string{"cnv_1"}})
	record, _ := store.Get(domainId, "member-1")
	Assert.IsTrue(err == nil, "put failed")
	Assert.Equals(30, record.EmailSummaryAfterMinutes)
	Assert.Equals("cnv_1", record.MutedConversationIds[0])
}

func (test *MemberSettingsStoreServiceTest) TestPutProfileKeepsPreferences() {
	domainId := NotifyTestSetup{}.Domain()
	store := NotifyTestSetup{}.SettingsStore()
	store.PutPreferences(domainId, "member-1", NotifySettings{EmailSummaryAfterMinutes: 60, MutedConversationIds: []string{}})
	err := store.PutProfile(domainId, "member-1", MemberProfilePatch{DisplayName: "Ana", PrimaryAddress: "ana@example.com", State: "active"})
	record, _ := store.Get(domainId, "member-1")
	Assert.IsTrue(err == nil, "put failed")
	Assert.Equals(60, record.EmailSummaryAfterMinutes)
	Assert.Equals("ana@example.com", record.PrimaryAddress)
}

func (test *MemberSettingsStoreServiceTest) TestForMembersGivesEveryAskedMember() {
	domainId := NotifyTestSetup{}.Domain()
	store := NotifyTestSetup{}.SettingsStore()
	store.PutPreferences(domainId, "member-1", NotifySettings{EmailSummaryAfterMinutes: 15, MutedConversationIds: []string{}})
	records, err := store.ForMembers(domainId, []string{"member-1", "member-2"})
	Assert.IsTrue(err == nil, "read failed")
	Assert.Equals(15, records["member-1"].EmailSummaryAfterMinutes)
	Assert.Equals("member-2", records["member-2"].MemberId)
}

func (test *MemberSettingsStoreServiceTest) TestForMembersFindsAMemberAfterMoreThanAThousandOtherRecords() {
	domainId := NotifyTestSetup{}.Domain()
	store := NotifyTestSetup{}.SettingsStore()
	test.fill(store, domainId, 1100)
	muted := store.PutPreferences(domainId, "member-last", NotifySettings{MutedConversationIds: []string{"cnv_1"}})
	records, err := store.ForMembers(domainId, []string{"member-last", "member-last", "member-never-seen"})
	Assert.IsTrue(muted == nil, "put failed")
	Assert.IsTrue(err == nil, "read failed")
	Assert.Equals("cnv_1", strings.Join(records["member-last"].MutedConversationIds, ","))
	Assert.Equals(2, len(records))
}

func (test *MemberSettingsStoreServiceTest) fill(store *MemberSettingsStoreService, domainId string, count int) {
	for index := range count {
		store.documents.insert(store.names.MemberSettings(domainId), store.defaults(domainId, "member-fill-"+strconv.Itoa(index)))
	}
}
