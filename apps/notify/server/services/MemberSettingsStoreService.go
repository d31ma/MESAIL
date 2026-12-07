import (
	"cmp"
	"slices"
)

// @Service
type MemberSettingsStoreService struct {
	// @Needs
	documents *DocumentsService
	// @Needs
	names *CollectionNamesService
}

func (store *MemberSettingsStoreService) Get(domainId string, memberId string) (MemberSettingsRecord, error) {
	found := []MemberSettingsRecord{}
	failure := store.documents.Matching(store.names.MemberSettings(domainId), store.byMember(memberId), 1, &found)
	return append(found, store.defaults(domainId, memberId))[0], failure
}

func (store *MemberSettingsStoreService) ForMembers(domainId string, memberIds []string) (map[string]MemberSettingsRecord, error) {
	return store.eachMember(domainId, store.distinct(memberIds))
}

func (store *MemberSettingsStoreService) PutPreferences(domainId string, memberId string, settings NotifySettings) error {
	record := store.defaults(domainId, memberId)
	record.EmailSummaryAfterMinutes, record.MutedConversationIds = settings.EmailSummaryAfterMinutes, settings.MutedConversationIds
	patch := MemberPreferencesPatch{EmailSummaryAfterMinutes: settings.EmailSummaryAfterMinutes, MutedConversationIds: settings.MutedConversationIds}
	return store.documents.Upsert(store.names.MemberSettings(domainId), store.byMember(memberId), record, patch)
}

func (store *MemberSettingsStoreService) PutProfile(domainId string, memberId string, profile MemberProfilePatch) error {
	record := store.defaults(domainId, memberId)
	record.DisplayName, record.PrimaryAddress, record.State = profile.DisplayName, profile.PrimaryAddress, profile.State
	return store.documents.Upsert(store.names.MemberSettings(domainId), store.byMember(memberId), record, profile)
}

func (store *MemberSettingsStoreService) byMember(memberId string) map[string]any {
	return map[string]any{"memberId": memberId}
}

func (store *MemberSettingsStoreService) defaults(domainId string, memberId string) MemberSettingsRecord {
	return MemberSettingsRecord{DomainId: domainId, MemberId: memberId, MutedConversationIds: []string{}}
}

func (store *MemberSettingsStoreService) eachMember(domainId string, memberIds []string) (map[string]MemberSettingsRecord, error) {
	records := map[string]MemberSettingsRecord{}
	var failure error
	for _, memberId := range memberIds {
		record, problem := store.Get(domainId, memberId)
		records[memberId], failure = record, cmp.Or(failure, problem)
	}
	return records, failure
}

func (store *MemberSettingsStoreService) distinct(memberIds []string) []string {
	return slices.Compact(slices.Sorted(slices.Values(memberIds)))
}
