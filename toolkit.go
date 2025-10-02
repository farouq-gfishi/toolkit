package toolkit

import "crypto/rand"

const allowedCharacters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-#=+"

type Tools struct{}

// RandomString generates a random string of the given length
func (tools *Tools) RandomString(nameLength int) string {
	randomStringRunes := make([]rune, nameLength)
	allowedCharacters := []rune(allowedCharacters)
	for index := range randomStringRunes {
		randomPrime, _ := rand.Prime(rand.Reader, len(allowedCharacters))
		randomIndex, characterSetSize := randomPrime.Uint64(), uint64(len(allowedCharacters))
		randomStringRunes[index] = allowedCharacters[randomIndex%characterSetSize]
	}
	return string(randomStringRunes)
}
