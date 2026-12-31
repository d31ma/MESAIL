package session

import (
	"os"
	"syscall"

	"mesail.dev/tools/cli/command"
)

type Lock struct {
	file *os.File
}

func (lock Lock) Held(home string) (Lock, error) {
	folder := Folder{Home: home}
	if err := folder.Prepare(); err != nil {
		return Lock{}, err
	}
	return lock.opened(folder)
}

func (lock Lock) Release() {
	lock.file.Close()
}

func (lock Lock) opened(folder Folder) (Lock, error) {
	file, err := os.OpenFile(folder.File("session.lock"), os.O_CREATE|os.O_RDWR, folder.OwnerOnly())
	if err != nil {
		return Lock{}, lock.refused()
	}
	lock.file = file
	return lock.waited()
}
func (lock Lock) waited() (Lock, error) {
	err := syscall.Flock(int(lock.file.Fd()), syscall.LOCK_EX)
	if err != nil {
		lock.Release()
		return Lock{}, lock.refused()
	}
	return lock, nil
}

func (Lock) refused() error {
	return command.ExitCodes{}.Unexpected().Failure("the session lock cannot be used")
}
