package keystore_test

import (
	"fmt"
	"path/filepath"
	"testing"
)

const strictReader = `#!/bin/sh
cd '%s' || exit 99
if [ "$1" != "-i" ]; then cat item; echo; exit 0; fi
read -r line
set -f
set -- $line
shift
while [ $# -gt 0 ]; do
	case "$1" in
	-U) ;;
	-s | -a) shift ;;
	-w) case "$2" in -* | "") exit 2 ;; esac
		printf '%%s' "$2" > item
		shift ;;
	-w*) printf '%%s' "${1#-w}" > item ;;
	*) exit 2 ;;
	esac
	shift
done
`

func TestSecretThatStartsWithADashIsStoredAsItIs(t *testing.T) {
	for _, secret := range []string{"-abc123_Z", "-", "--", "-w", "-U", "plain"} {
		tool := fake(t, "security", answer{})
		written(t, filepath.Join(tool.folder, "security"), fmt.Sprintf(strictReader, tool.folder), 0o700)
		store := tool.store(t, "darwin")
		if err := store.Save(owner(), secret); err != nil {
			t.Errorf("%q: %v", secret, err)
			continue
		}
		if got, err := store.Read(owner()); err != nil || got != secret {
			t.Errorf("%q: got %q, %v", secret, got, err)
		}
	}
}
