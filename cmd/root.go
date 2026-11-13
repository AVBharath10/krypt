// Package cmd holds krypt's commands, one file per command.
package cmd

import (
	"fmt"
	"os"
)

const (
	defaultKeyID  = "alias/backend-config-secrets"
	defaultRegion = "ap-south-1"
	kmsPrefix     = "kms:"
)

const usage = `krypt - encrypt/decrypt values with AWS KMS (kms:<base64> format)

usage:
  krypt login               copy your 3 "export AWS_..." lines first, then run this; saved to ~/.krypt/credentials
  krypt whoami              show which AWS identity is in use
  krypt encrypt [value]     print kms:<ciphertext>; reads stdin when no value is given
  krypt decrypt [kms:...]   print the plaintext; reads stdin when no value is given
  krypt logout              delete the saved credentials

flags (encrypt/decrypt/whoami):
  -key     KMS key id or alias  (default %s, or $KRYPT_KEY_ID)
  -region  AWS region           (default %s, or $KRYPT_REGION)
  -raw     encrypt: print the ciphertext without the "kms:" prefix

Prefer stdin over an argument for secrets so they stay out of shell history:
  printf '%%s' 'my-password' | krypt encrypt
  pbpaste | krypt encrypt
One trailing newline on stdin is dropped, so "echo value | krypt encrypt" also works.

Without "krypt login", the normal aws CLI credentials are used (AWS_PROFILE, env vars, SSO).
`

// Execute runs the command named by args[0] and returns the process exit code.
func Execute(args []string) int {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, usage, defaultKeyID, defaultRegion)
		return 2
	}
	var err error
	switch name, rest := args[0], args[1:]; name {
	case "login":
		err = Login(os.Stdin)
	case "logout":
		err = Logout()
	case "whoami":
		err = Whoami(rest)
	case "encrypt":
		err = Encrypt(rest)
	case "decrypt":
		err = Decrypt(rest)
	case "-h", "--help", "help":
		fmt.Printf(usage, defaultKeyID, defaultRegion)
	default:
		err = fmt.Errorf("unknown command %q (run krypt help)", name)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	return 0
}
