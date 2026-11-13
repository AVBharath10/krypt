package cmd

import (
	"errors"
	"fmt"
)

// Encrypt prints kms:<base64 ciphertext> (or just the ciphertext with -raw).
func Encrypt(args []string) error {
	o, err := parseFlags("encrypt", args)
	if err != nil {
		return err
	}
	plain, err := input(o.rest)
	if err != nil {
		return err
	}
	if len(plain) == 0 {
		return errors.New("nothing to encrypt")
	}
	if len(plain) > 4096 {
		return fmt.Errorf("value is %d bytes; KMS encrypts at most 4096 (encrypt the fields inside a JSON separately)", len(plain))
	}
	ct, err := runAWS(plain, "kms", "encrypt", "--region", o.region, "--key-id", o.key,
		"--plaintext", "fileb:///dev/stdin", "--query", "CiphertextBlob", "--output", "text")
	if err != nil {
		return err
	}
	if !o.raw {
		ct = kmsPrefix + ct
	}
	fmt.Println(ct)
	return nil
}
