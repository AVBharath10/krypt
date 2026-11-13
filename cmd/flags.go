package cmd

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

type opts struct {
	key, region string
	raw         bool
	rest        []string
}

func parseFlags(name string, args []string) (opts, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	o := opts{}
	fs.StringVar(&o.key, "key", envOr("KRYPT_KEY_ID", defaultKeyID), "KMS key id or alias")
	fs.StringVar(&o.region, "region", envOr("KRYPT_REGION", defaultRegion), "AWS region")
	fs.BoolVar(&o.raw, "raw", false, "print ciphertext without the kms: prefix")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	o.rest = fs.Args()
	return o, nil
}

func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// input returns the value from the argument, or from stdin with one trailing newline removed.
func input(rest []string) ([]byte, error) {
	if len(rest) > 1 {
		return nil, errors.New("give one value (quote it), or pipe it on stdin")
	}
	if len(rest) == 1 {
		return []byte(rest[0]), nil
	}
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		fmt.Fprintln(os.Stderr, "Enter the value, then press Ctrl-D:")
	}
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimSuffix(data, []byte("\n"))
	data = bytes.TrimSuffix(data, []byte("\r"))
	return data, nil
}
