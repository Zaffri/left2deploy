package core

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const serviceName = "github.com/zaffri/left2deploy"
const user = "anon"

func StoreSecret(token string) (bool, error) {
	err := keyring.Set(serviceName, user, token)

	if err != nil {
		return false, errors.New("failed to save token to keychain")
	}

	return true, nil
}

func GetSecret() (string, error) {
	secret, err := keyring.Get(serviceName, user)

	if err != nil {
		if !errors.Is(err, keyring.ErrNotFound) {
			return "", errors.New("failed to get token from keychain")
		}
	}
	return secret, nil
}
