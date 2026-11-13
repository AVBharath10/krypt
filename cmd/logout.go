package cmd

import (
	"errors"
	"fmt"
	"os"
)

// Logout deletes the saved credentials.
func Logout() error {
	p, err := credPath()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	fmt.Fprintln(os.Stderr, "removed", p)
	return nil
}
