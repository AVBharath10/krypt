package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Login reads the credentials from a pipe if there is one, otherwise from the clipboard,
// saves them to ~/.krypt/credentials and shows the identity they belong to.
// Pasting into the terminal doesn't work: macOS cuts a typed line at 1024 bytes, and the
// session token line is longer, so it never arrives complete.
func Login(in *os.File) error {
	var src io.Reader = in
	if fi, err := in.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		clip, err := exec.Command("pbpaste").Output()
		if err != nil {
			return errors.New("couldn't read the clipboard; pipe the lines in instead: pbpaste | krypt login")
		}
		fmt.Fprintln(os.Stderr, "reading the 3 export AWS_... lines from the clipboard")
		src = bytes.NewReader(clip)
	}
	creds, err := parseCreds(src)
	if err != nil {
		return fmt.Errorf("%v\n-> copy all 3 `export AWS_...` lines first, then run krypt login", err)
	}
	p, err := credPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	var b strings.Builder
	for _, k := range credKeys {
		fmt.Fprintf(&b, "%s=%s\n", k, creds[k])
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "saved to", p)
	return Whoami(nil)
}
