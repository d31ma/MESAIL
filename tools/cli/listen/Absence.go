package listen

import (
	"errors"
	"time"

	"mesail.dev/tools/cli/command"
)

type Absence struct {
	Patience Patience
	Wait     time.Duration
	Waited   time.Duration
}

func (absence Absence) after(opened bool, failure error) Absence {
	return absence.forgotten(opened).counted(failure)
}

func (absence Absence) bearable(failure error) bool {
	return failure == nil || absence.passing(failure) && absence.Waited <= absence.Patience.Limit
}

func (absence Absence) rest(pace <-chan time.Time) {
	if absence.Wait == 0 {
		<-pace
		return
	}
	time.Sleep(absence.Wait)
}

func (absence Absence) forgotten(opened bool) Absence {
	if opened {
		return Absence{Patience: absence.Patience}
	}
	return absence
}

func (absence Absence) counted(failure error) Absence {
	if failure == nil {
		return absence
	}
	return absence.longer()
}

func (absence Absence) longer() Absence {
	const growth = 2
	absence.Wait = min(max(growth*absence.Wait, absence.Patience.First), absence.Patience.Longest)
	absence.Waited += absence.Wait
	return absence
}

func (Absence) passing(failure error) bool {
	known := command.Failure{}
	return errors.As(failure, &known) && known.Exit == command.ExitCodes{}.Unavailable().Number
}
