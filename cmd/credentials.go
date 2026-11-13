package cmd

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var credKeys = []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN"}

func credPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".krypt", "credentials"), nil
}

var exportLine = regexp.MustCompile(`^\s*(?:export\s+)?(AWS_[A-Z_]+)\s*=\s*(.*?)\s*$`)

// parseCreds reads lines like `export AWS_ACCESS_KEY_ID="..."` (quotes optional).
func parseCreds(r io.Reader) (map[string]string, error) {
	creds := map[string]string{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024) // session tokens are long
	for sc.Scan() {
		m := exportLine.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		creds[m[1]] = strings.Trim(m[2], `"'`)
		if hasAll(creds) {
			break
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	for _, k := range credKeys {
		if creds[k] == "" {
			return nil, fmt.Errorf("missing %s in pasted input", k)
		}
	}
	return creds, nil
}

func hasAll(creds map[string]string) bool {
	for _, k := range credKeys {
		if creds[k] == "" {
			return false
		}
	}
	return true
}

// awsEnv is the environment for the aws CLI: saved credentials, if any, replace the AWS_*
// credential vars from the shell. Without saved credentials the shell's own setup is used.
func awsEnv() ([]string, error) {
	p, err := credPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return os.Environ(), nil
	}
	if err != nil {
		return nil, err
	}
	creds, err := parseCreds(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s is corrupt (%v); run krypt login again", p, err)
	}
	env := []string{}
	for _, kv := range os.Environ() {
		name := kv[:strings.IndexByte(kv, '=')+1]
		if name == "AWS_PROFILE=" || name == "AWS_ACCESS_KEY_ID=" || name == "AWS_SECRET_ACCESS_KEY=" || name == "AWS_SESSION_TOKEN=" {
			continue
		}
		env = append(env, kv)
	}
	for _, k := range credKeys {
		env = append(env, k+"="+creds[k])
	}
	return env, nil
}
