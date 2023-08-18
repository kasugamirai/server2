package cmd

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"github.com/urfave/cli/v2"

	"bytes"
	"crypto/subtle"
)

var errPKCS7Padding = errors.New("pkcs7pad: bad padding")

// Pad appends PKCS#7 padding to the given buffer such that the resulting slice
// of bytes has a length divisible by the given size. If you are using this
// function to pad a plaintext before encrypting it with a block cipher, the
// size should be equal to the block size of the cipher (e.g., aes.BlockSize).
func Pad(buf []byte, size int) []byte {
	if size < 1 || size > 255 {
		panic(fmt.Sprintf("pkcs7pad: inappropriate block size %d", size))
	}
	i := size - (len(buf) % size)
	return append(buf, bytes.Repeat([]byte{byte(i)}, i)...)
}

// Unpad returns a subslice of the input buffer with trailing PKCS#7 padding
// removed. It checks the correctness of the padding bytes in constant time, and
// returns an error if the padding bytes are malformed.
func Unpad(buf []byte) ([]byte, error) {
	if len(buf) == 0 {
		return nil, errPKCS7Padding
	}

	// Here be dragons. We're attempting to check the padding in constant
	// time. The only piece of information here which is public is len(buf).
	// This code is modeled loosely after tls1_cbc_remove_padding from
	// OpenSSL.
	padLen := buf[len(buf)-1]
	toCheck := 255
	good := 1
	if toCheck > len(buf) {
		toCheck = len(buf)
	}
	for i := 0; i < toCheck; i++ {
		b := buf[len(buf)-1-i]

		outOfRange := subtle.ConstantTimeLessOrEq(int(padLen), i)
		equal := subtle.ConstantTimeByteEq(padLen, b)
		good &= subtle.ConstantTimeSelect(outOfRange, 1, equal)
	}

	good &= subtle.ConstantTimeLessOrEq(1, int(padLen))
	good &= subtle.ConstantTimeLessOrEq(int(padLen), len(buf))

	if good != 1 {
		return nil, errPKCS7Padding
	}

	return buf[:len(buf)-int(padLen)], nil
}

var ToolkitCli = &cli.Command{
	Name:  "toolkit",
	Usage: "various toolkit",
	Subcommands: []*cli.Command{
		{
			Name:    "build_json",
			Aliases: []string{"b"},
			Usage:   "build sample json",
			Flags: []cli.Flag{

				&cli.StringFlag{
					Name:     "password",
					Value:    "demo",
					Usage:    "password for AES",
					Required: false,
					Aliases:  []string{"p"},
					Action: func(c *cli.Context, s string) error {
						argPattern := `^[a-zA-Z0-9_]+$`
						re := regexp.MustCompile(argPattern)
						if re.MatchString(s) {
							return nil
						} else {
							return errors.New("key must be an identifier(a-z 0-9 _)")
						}
					},
				},
			},
			Action: func(cliCtx *cli.Context) error {
				dict := map[string]any{
					"name": "dev",
					"msg":  "hello world",
				}
				relayList := []RelayItem{
					{
						Relay: "au.relayable.org",
						Extra: "tips",
					},
					{
						Relay: "relay.nostr.au",
					},
				}
				jsonBuf, _ := json.Marshal(relayList)
				password := cliCtx.String("password")
				hasher := sha256.New()
				hasher.Write([]byte(password))
				hashedKey := hasher.Sum(nil)
				fmt.Printf("hashedKey: %X\n", hashedKey)
				block, _ := aes.NewCipher(hashedKey)

				iv, _ := hex.DecodeString("00000000000000000000000000000000")
				fmt.Printf("hashedKey b64 %s\n", base64.StdEncoding.EncodeToString(hashedKey))
				fmt.Printf("iv b64 %s\n", base64.StdEncoding.EncodeToString(iv))

				encrypter := cipher.NewCBCEncrypter(block, iv)

				plainText := Pad(jsonBuf, aes.BlockSize)
				cryptText := make([]byte, len(plainText))
				encrypter.CryptBlocks(cryptText, plainText)

				s := base64.StdEncoding.EncodeToString(cryptText)
				fmt.Printf("text is %s\n", s)

				dict["hex"] = s
				js, _ := json.MarshalIndent(dict, "", "  ")
				fmt.Printf("json is\n%s\n", js)

				return nil
			},
		},
	},
}

type (
	RelayItem struct {
		Relay string
		Extra string
	}
)
