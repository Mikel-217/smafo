package templates

import (
	"crypto/rand"
	"math/big"
	"os"
	"path"
	"strings"
)

// Loads the wanted template into memory
// Replaces the wanted stuff with random user and pw
//
// see "templates/constants" for the key's
//
// TODO (MK): this code is a bit messy -> replace this with something nicer ;)
func TemplateHandler(wantedTemplate, hostName string) (string, error) {

	rootPw, err := generateRandomString(27)

	if err != nil {
		return "", err
	}

	userPw, err := generateRandomString(21)

	if err != nil {
		return "", err
	}

	userName := "user"

	tmp, err := generateRandomString(5)

	if err != nil {
		return "", err
	}

	userName += tmp

	currDir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(path.Join(currDir, "conf", wantedTemplate+".yaml"))

	if err != nil {
		return "", err
	}

	r := strings.NewReplacer(HOSTNAME_KEY, hostName, USERNAME_KEY, userName, PW_KEY, userPw, ROOT_PW_KEY, rootPw)
	result := r.Replace(string(content))
	return result, nil
}

// Generates a random string for the requested length
func generateRandomString(length uint) (string, error) {

	key := make([]rune, length)

	max := big.NewInt(int64(len(ALL_CHARACTER)))

	for i := range key {
		tmp, err := rand.Int(rand.Reader, max)

		if err != nil {
			return "", err
		}

		key[i] = ALL_CHARACTER[tmp.Int64()]
	}
	return string(key), nil
}
