package shortener

import "crypto/rand"

const (
	shortCodeLength = 10
	maxGenerateTry  = 32
	alphabet        = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
)

const maxRandomByte = 252 // largest multiple of 63 below 256

func generateShortCode() (string, error) {
	code := make([]byte, shortCodeLength)
	random := make([]byte, shortCodeLength)

	for i := 0; i < shortCodeLength; {
		if _, err := rand.Read(random); err != nil {
			return "", err
		}

		for _, b := range random {
			if b >= maxRandomByte {
				continue
			}

			code[i] = alphabet[int(b)%len(alphabet)]
			i++

			if i == shortCodeLength {
				break
			}
		}
	}

	return string(code), nil
}
