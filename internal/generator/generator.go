package generator

import (
	"crypto/rand"
	"math/big"
)

type Options struct {
	Length  int
	Count   int
	Upper   bool
	Lower   bool
	Digits  bool
	Symbols bool
}

func buildCharset(opts Options) string {
	var charset string
	if opts.Upper {
		charset += "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	if opts.Lower {
		charset += "abcdefghijklmnopqrstuvwxyz"
	}
	if opts.Digits {
		charset += "0123456789"
	}
	if opts.Symbols {
		charset += "!@#$%^&*()-+"
	}
	return charset
}

func Build(opts Options) (string, error) {
	var password string
	charset := buildCharset(opts)
	length := big.NewInt(int64(len(charset)))

	for i := 0; i < opts.Length; i++ {
		charRand, err := rand.Int(rand.Reader, length)
		if err != nil {
			return "", err
		}
		password += string(charset[charRand.Int64()])

	}
	return password, nil
}
