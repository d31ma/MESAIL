package files

import (
	"io/fs"
	"os"
	"time"
)

type Leftovers struct {
	Root *os.Root
}

func (leftovers Leftovers) Clear() {
	entries, _ := fs.ReadDir(leftovers.Root.FS(), ".")
	leftovers.cleared(entries)
}

func (leftovers Leftovers) cleared(entries []fs.DirEntry) {
	for _, each := range entries {
		leftovers.dropped(each)
	}
}

func (leftovers Leftovers) dropped(entry fs.DirEntry) {
	if leftovers.abandoned(entry) {
		_ = leftovers.Root.Remove(entry.Name())
	}
}

func (leftovers Leftovers) abandoned(entry fs.DirEntry) bool {
	return (PartName{}).Matches(entry.Name()) && entry.Type().IsRegular() && leftovers.old(entry)
}

func (leftovers Leftovers) old(entry fs.DirEntry) bool {
	const safeAge = 24 * time.Hour
	info, err := entry.Info()
	return err == nil && time.Since(info.ModTime()) > safeAge
}
