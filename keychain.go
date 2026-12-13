package main

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const keychainService = "com.wpfolderly.rex-jira"
const keychainAccount = "default"

func loadKeychain() (settings, error) {
	raw, err := keyring.Get(keychainService, keychainAccount)
	if errors.Is(err, keyring.ErrNotFound) {
		return settings{}, nil
	}
	if err != nil {
		return settings{}, errors.New("Không đọc được macOS Keychain. Hãy mở khóa và cho phép truy cập.")
	}
	return decodeSettings([]byte(raw))
}

func saveKeychain(raw []byte) error {
	// go-keyring encodes the data as base64 in a single security -i line (4095 bytes).
	if len(raw) > 2950 {
		return errors.New("Cấu hình quá dài cho macOS Keychain. Kiểm tra lại URL, email và token.")
	}
	if err := keyring.Set(keychainService, keychainAccount, string(raw)); err != nil {
		return errors.New("Không lưu được vào macOS Keychain. Hãy mở khóa và cho phép truy cập.")
	}
	return nil
}
