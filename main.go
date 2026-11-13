// krypt encrypts and decrypts values with AWS KMS in the "kms:<base64>" format our services
// decrypt at startup. Every AWS call is made by running the aws CLI.
package main

import (
	"os"

	"krypt/cmd"
)

func main() {
	os.Exit(cmd.Execute(os.Args[1:]))
}
