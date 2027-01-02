package listen

import (
	"encoding/json"
	"os"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Journal struct {
	Home string
}

func (journal Journal) Load() (Memory, error) {
	record, err := session.RecordFile{}.At(journal.Home).Read()
	if err != nil {
		return Memory{}, err
	}
	content, _ := os.ReadFile(journal.path())
	return journal.decoded(content, Memory{}.Of(record.Server+" "+record.Username)), nil
}

func (journal Journal) Save(memory Memory) error {
	content, err := json.Marshal(memory.Trimmed())
	if err != nil {
		return journal.refused()
	}
	return journal.stored(content, journal.path()+".new")
}

func (journal Journal) path() string {
	return session.Folder{Home: journal.Home}.File("listen.json")
}

func (Journal) decoded(content []byte, fresh Memory) Memory {
	kept := Memory{}
	if json.Unmarshal(content, &kept) != nil || kept.Owner != fresh.Owner {
		return fresh
	}
	return fresh.Restored(kept)
}

func (journal Journal) stored(content []byte, draft string) error {
	if os.WriteFile(draft, content, session.Folder{}.FileMode()) != nil {
		return journal.refused()
	}
	return journal.renamed(draft)
}

func (journal Journal) renamed(draft string) error {
	if os.Rename(draft, journal.path()) != nil {
		return journal.refused()
	}
	return nil
}

func (Journal) refused() error {
	return command.ExitCodes{}.Unexpected().Failure("the file of last seen ids cannot be written")
}
