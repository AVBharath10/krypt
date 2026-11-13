package cmd

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
)

// runAWS runs the aws CLI with the krypt credentials, feeding stdin to it.
func runAWS(stdin []byte, args ...string) (string, error) {
	env, err := awsEnv()
	if err != nil {
		return "", err
	}
	c := exec.Command("aws", args...)
	c.Env = env
	c.Stdin = bytes.NewReader(stdin)
	var out, errOut bytes.Buffer
	c.Stdout, c.Stderr = &out, &errOut
	if err := c.Run(); err != nil {
		msg := strings.TrimSpace(errOut.String())
		if strings.Contains(msg, "ExpiredToken") || strings.Contains(msg, "NoCredentials") || strings.Contains(msg, "Unable to locate credentials") {
			msg += "\n-> credentials are missing or expired: run `krypt login` with fresh ones"
		}
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	return strings.TrimSpace(out.String()), nil
}
