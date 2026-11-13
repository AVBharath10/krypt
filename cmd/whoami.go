package cmd

import "fmt"

// Whoami prints the ARN of the AWS identity krypt is using.
func Whoami(args []string) error {
	o, err := parseFlags("whoami", args)
	if err != nil {
		return err
	}
	arn, err := runAWS(nil, "sts", "get-caller-identity", "--region", o.region, "--query", "Arn", "--output", "text")
	if err != nil {
		return err
	}
	fmt.Println(arn)
	return nil
}
