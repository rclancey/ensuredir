package ensuredir

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func EnsureDir(dn string) error {
	st, err := os.Stat(dn)
	if err == nil {
		if st.IsDir() {
			return nil
		}
		return fmt.Errorf("%w: %s exists and is not a directory", os.ErrExist, dn)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("can't stat %s: %w", dn, err)
	}
	return os.MkdirAll(dn, 0775)
}

func EnsureDirFor(fn string) error {
	return EnsureDir(filepath.Dir(fn))
}
