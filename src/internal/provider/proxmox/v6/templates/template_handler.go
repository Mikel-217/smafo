package templates

import (
	"crypto/rand"
	"math/big"
	"os"
	"path"
	"strings"
)

type Template struct {
	Hostname        string
	TemplateName    string
	RootPw          string
	UserName        string
	UserPw          string
	TemplateContent string
}

// Loads the wanted template into memory
// Replaces the wanted stuff with random user and pw
//
// see "templates/constants" for the key's
func TemplateHandler(wantedTemplate, hostName string) (Template, error) {
	rootPw, err := generateRandomString(27)

	// We check once for an error and then just fire and forget
	if err != nil {
		return Template{}, err
	}

	userPw, _ := generateRandomString(21)

	userName := "user"
	tmp, _ := generateRandomString(5)

	currDir, err := os.Getwd()

	if err != nil {
		return Template{}, err
	}

	content, err := os.ReadFile(path.Join(currDir, "conf", wantedTemplate+".yaml"))

	if err != nil {
		return Template{}, err
	}

	r := strings.NewReplacer(HOSTNAME_KEY, hostName, USERNAME_KEY, userName, PW_KEY, userPw, ROOT_PW_KEY, rootPw)
	result := r.Replace(string(content))

	return Template{
		Hostname:        hostName,
		TemplateName:    wantedTemplate,
		RootPw:          rootPw,
		UserName:        userName + tmp,
		UserPw:          userPw,
		TemplateContent: result,
	}, nil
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
