package cmd

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Decrypt prints the plaintext of a kms:<base64> (or raw base64) ciphertext.
func Decrypt(args []string) error {
	o, err := parseFlags("decrypt", args)
	if err != nil {
		return err
	}
	in, err := input(o.rest)
	if err != nil {
		return err
	}
	b64 := strings.Join(strings.Fields(strings.TrimPrefix(strings.TrimSpace(string(in)), kmsPrefix)), "")
	blob, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return errors.New("input is not kms:<base64> (or raw base64) ciphertext")
	}
	out, err := runAWS(blob, "kms", "decrypt", "--region", o.region,
		"--ciphertext-blob", "fileb:///dev/stdin", "--query", "Plaintext", "--output", "text")
	if err != nil {
		return err
	}
	plain, err := base64.StdEncoding.DecodeString(out)
	if err != nil {
		return fmt.Errorf("unexpected aws output: %v", err)
	}
	os.Stdout.Write(plain)
	if fi, err := os.Stdout.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		fmt.Println() // newline only for humans, not when piped
	}
	return nil
}
