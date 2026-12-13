package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"rex-jira/jira"
)

type settings struct{ URL, Email, Token, BoardID string }

func (s settings) client() (*jira.Client, error) {
	values := map[string]string{"JIRA_URL": s.URL, "JIRA_EMAIL": s.Email, "JIRA_TOKEN": s.Token, "JIRA_BOARD_ID": s.BoardID}
	return jira.New(func(k string) string { return values[k] })
}

func credentialPath() (string, error) {
	if runtime.GOOS == "darwin" {
		return keychainService, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "rex", "rex-jira.cred"), nil
}

func crypt(data []byte, encrypt bool) ([]byte, error) {
	args := []string{"decrypt", "--name=rex-jira", "-", "-"}
	if encrypt {
		args = []string{"encrypt", "--with-key=host", "--name=rex-jira", "-", "-"}
	}
	cmd := exec.Command("/usr/bin/systemd-creds", args...)
	cmd.Stdin = bytes.NewReader(data)
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New("Không xử lý được cấu hình Jira. Kiểm tra systemd-creds và quyền truy cập khóa máy chủ.")
	}
	return out, nil
}

func loadSettings(path string) (settings, error) {
	if path == keychainService {
		return loadKeychain()
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return settings{}, nil
	}
	if err != nil {
		return settings{}, err
	}
	raw, err := crypt(data, false)
	if err != nil {
		return settings{}, err
	}
	return decodeSettings(raw)
}

func decodeSettings(raw []byte) (settings, error) {
	var s settings
	if json.Unmarshal(raw, &s) != nil || s.Token == "" {
		return settings{}, errors.New("Cấu hình Jira không hợp lệ")
	}
	return s, nil
}

func storeSettings(path string, s settings) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if path == keychainService {
		return saveKeychain(raw)
	}
	data, err := crypt(raw, true)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".jira-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func parseSettings(in io.Reader, old settings) (settings, error) {
	data, err := io.ReadAll(io.LimitReader(in, 16385))
	if err != nil || len(data) > 16384 || bytes.ContainsAny(data, "\r\x00") || bytes.Count(data, []byte("\n")) != 2 {
		return settings{}, errors.New("Dữ liệu cấu hình Jira không hợp lệ")
	}
	fields := strings.Split(string(data), "\n")
	s := settings{URL: strings.TrimSuffix(strings.TrimSpace(fields[0]), "/"), Email: strings.TrimSpace(fields[1]), Token: strings.TrimSpace(fields[2])}
	if s.URL == old.URL && s.Email == old.Email {
		s.BoardID = old.BoardID
	}
	if s.Token == "" {
		if s.URL != old.URL || s.Email != old.Email || old.Token == "" {
			return settings{}, errors.New("Hãy nhập token cho site và email này.")
		}
		s.Token = old.Token
	}
	return s, nil
}

func configure(save bool) error {
	path, err := credentialPath()
	if err != nil {
		return err
	}
	old, err := loadSettings(path)
	if err != nil {
		return err
	}
	if !save {
		if old.Token != "" {
			fmt.Printf("%s\n%s", old.URL, old.Email)
		} else if os.Getenv("JIRA_TOKEN") != "" && os.Getenv("JIRA_URL") != "" && os.Getenv("JIRA_EMAIL") != "" {
			fmt.Print("env")
		}
		return nil
	}
	s, err := parseSettings(os.Stdin, old)
	if err != nil {
		return err
	}
	return verifyAndStore(path, s)
}

func verifyAndStore(path string, s settings) error {
	c, err := s.client()
	if err != nil {
		return err
	}
	if err = c.Verify(context.Background()); err != nil {
		return err
	}
	if _, err = c.BoardColumns(context.Background()); err != nil {
		return err
	}
	return storeSettings(path, s)
}

func configuredClient(sidebar bool) (*jira.Client, error) {
	if !sidebar && (os.Getenv("JIRA_URL") != "" || os.Getenv("JIRA_EMAIL") != "" || os.Getenv("JIRA_TOKEN") != "") {
		return jira.New(os.Getenv)
	}
	path, err := credentialPath()
	if err != nil {
		return nil, err
	}
	s, err := loadSettings(path)
	if err != nil {
		return nil, err
	}
	if s.Token != "" {
		return s.client()
	}
	return jira.New(os.Getenv)
}
