# krypt 🔐

Encrypt and decrypt values with AWS KMS in the `kms:<base64>` format that our services
(nammayatri Dhall configs, control-center, db-manager) decrypt at startup. It runs the `aws`
CLI for every call, so you need `aws` installed.

## Build

```sh
brew install go          # if needed
cd ~/code/krypt && go build -o krypt . && mv krypt /usr/local/bin/   # or anywhere on PATH
```

## Use

```sh
krypt login                    # copy the 3 `export AWS_...` lines first; it reads the clipboard
krypt whoami                   # check the identity

printf '%s' 'my-password' | krypt encrypt     # -> kms:AQICAH...
pbpaste | krypt encrypt                        # encrypt what's on the clipboard
krypt decrypt 'kms:AQICAH...'                  # -> my-password

krypt logout                   # delete ~/.krypt/credentials
```

- The defaults are key `alias/backend-config-secrets` and region `ap-south-1`. Override them
  with `-key` and `-region`, or with `KRYPT_KEY_ID` and `KRYPT_REGION`.
- `encrypt -raw` prints the ciphertext without the `kms:` prefix. That's the format the R ETL
  jobs expect.
- Pass secrets on stdin rather than as an argument, so they stay out of your shell history.
  One trailing newline is dropped, so `echo value | krypt encrypt` gives the same result as `printf`.
- If you never run `login`, the normal aws CLI credentials are used (env vars, `AWS_PROFILE`, SSO).
- KMS can encrypt at most 4096 bytes. For bigger JSON values, encrypt each field separately.
