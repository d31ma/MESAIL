package listen

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"mesail.dev/tools/cli/mail"
)

type Memory struct {
	Owner   string            `json:"owner"`
	Started bool              `json:"started"`
	Since   string            `json:"since"`
	Cursors map[string]string `json:"cursors"`
	Reads   map[string]string `json:"reads"`
	Told    map[string]string `json:"told"`
}

func (Memory) Of(owner string) Memory {
	return Memory{Owner: owner, Cursors: map[string]string{}, Reads: map[string]string{}, Told: map[string]string{}}
}

func (memory Memory) Restored(kept Memory) Memory {
	maps.Copy(memory.Cursors, kept.Cursors)
	maps.Copy(memory.Reads, kept.Reads)
	maps.Copy(memory.Told, kept.Told)
	memory.Started, memory.Since = kept.Started, kept.Since
	return memory
}

func (memory *Memory) Begin(summaries []Summary) {
	memory.keptAll(summaries)
	memory.Started = true
}

func (memory Memory) Changed(summaries []Summary) []SyncCursor {
	return memory.behind(summaries)
}

func (memory Memory) Further(synced Synced) []SyncCursor {
	return memory.unfinished(synced)
}

func (memory Memory) Advance(conversation string, cursor string) {
	memory.Cursors[conversation] = cursor
}

func (memory Memory) Forget(conversation string) {
	delete(memory.Cursors, conversation)
	delete(memory.Reads, conversation)
}

func (memory Memory) Due(message mail.Message) bool {
	return memory.later(memory.Stamp(message), memory.Since) && memory.untold(message) && memory.ofEmail(message)
}

func (memory Memory) Kind(message mail.Message) string {
	return memory.kind(message)
}

func (memory Memory) Heard(change Change, message mail.Message) {
	memory.noted(change, memory.Stamp(message))
}

func (memory Memory) Moved(summary Summary) bool {
	return summary.ReadMessageID != "" && summary.ReadMessageID != memory.Reads[summary.ConversationID]
}

func (memory Memory) Trimmed() Memory {
	return memory.bounded()
}

func (memory Memory) bounded() Memory {
	const most = 2000
	if len(memory.Told) <= most {
		return memory
	}
	return memory.shortened(most / 2)
}

func (memory *Memory) keptAll(summaries []Summary) {
	for _, summary := range summaries {
		memory.kept(summary)
	}
}

func (memory *Memory) kept(summary Summary) {
	memory.Cursors[summary.ConversationID] = summary.LastChangeID
	memory.Reads[summary.ConversationID] = summary.ReadMessageID
	memory.Since = slices.MaxFunc([]string{memory.Since, summary.LastMessageAt}, memory.compared)
}

func (memory Memory) behind(summaries []Summary) []SyncCursor {
	cursors := []SyncCursor{}
	for _, summary := range summaries {
		cursors = append(cursors, memory.cursor(summary)...)
	}
	return cursors
}

func (memory Memory) cursor(summary Summary) []SyncCursor {
	if summary.LastChangeID == memory.Cursors[summary.ConversationID] {
		return nil
	}
	return []SyncCursor{{ConversationID: summary.ConversationID, After: memory.Cursors[summary.ConversationID]}}
}

func (Memory) unfinished(synced Synced) []SyncCursor {
	if !synced.More {
		return nil
	}
	return []SyncCursor{{ConversationID: synced.ConversationID, After: synced.Next}}
}

func (memory Memory) untold(message mail.Message) bool {
	return memory.Told[message.MessageID] != memory.Stamp(message)
}

func (memory Memory) ofEmail(message mail.Message) bool {
	return message.Email != nil || memory.Told[message.MessageID] != ""
}

func (memory Memory) kind(message mail.Message) string {
	switch {
	case message.DeletedAt != "":
		return "message.deleted"
	case memory.Told[message.MessageID] == "" && memory.later(message.CreatedAt, memory.Since):
		return "message.created"
	}
	return "message.edited"
}

func (memory Memory) noted(change Change, stamp string) {
	if change.Type == "read.moved" {
		memory.Reads[change.ConversationID] = change.MessageID
		return
	}
	memory.Told[change.MessageID] = stamp
}

func (Memory) Stamp(message mail.Message) string {
	return cmp.Or(message.DeletedAt, message.EditedAt, message.CreatedAt)
}

func (memory Memory) later(first string, second string) bool {
	return memory.compared(first, second) > 0
}

func (memory Memory) compared(first string, second string) int {
	return memory.moment(first).Compare(memory.moment(second))
}

func (Memory) moment(text string) time.Time {
	moment, _ := time.Parse(time.RFC3339, text)
	return moment
}

func (memory Memory) shortened(count int) Memory {
	stamps := slices.SortedFunc(maps.Values(memory.Told), memory.compared)
	memory.Since = stamps[len(stamps)-count-1]
	maps.DeleteFunc(memory.Told, func(_ string, stamp string) bool { return !memory.later(stamp, memory.Since) })
	return memory
}
