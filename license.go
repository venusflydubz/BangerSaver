package main

// Serial key activation. A key is checked against the fingerprints built into
// the app (res/license/keys.bin) and, once accepted, saved on this computer:
//   Windows: %AppData%\Banger Saver\license.key
//   Mac:     ~/Library/Application Support/Banger Saver/license.key

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"bangersaver/internal/license"
)

//go:embed res/license/keys.bin
var embeddedKeys []byte

var validKeys = func() license.Set {
	s := license.Decode(embeddedKeys)
	for _, k := range extraKeys { // test-only keys in -tags citest builds; none in release builds
		if b, ok := license.Normalize(k); ok {
			s.Add(license.Hash(b))
		}
	}
	return s
}()

var (
	errKeyFormat  = errors.New("That doesn't look like a Banger Saver key. Keys look like BSVR-XXXX-XXXX-XXXX-XXXX.")
	errKeyUnknown = errors.New("That key isn't valid. Check it against your purchase email - every letter and number counts.")
)

const lockedMessage = "Banger Saver isn't activated yet. Open Banger Saver and enter the serial key from your purchase email."

func licenseFile() string {
	dir := os.Getenv("BANGERSAVER_LICENSE_DIR")
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			base = os.TempDir()
		}
		dir = filepath.Join(base, "Banger Saver")
	}
	return filepath.Join(dir, "license.key")
}

// checkKey returns the key body if the key is a real Banger Saver key.
func checkKey(input string) (string, error) {
	body, ok := license.Normalize(input)
	if !ok {
		return "", errKeyFormat
	}
	if !validKeys.Contains(license.Hash(body)) {
		return "", errKeyUnknown
	}
	return body, nil
}

// currentLicense returns the activated key body, if this computer is activated.
func currentLicense() (string, bool) {
	data, err := os.ReadFile(licenseFile())
	if err != nil {
		return "", false
	}
	body, err := checkKey(strings.TrimSpace(string(data)))
	return body, err == nil
}

func activateKey(input string) (string, error) {
	body, err := checkKey(input)
	if err != nil {
		return "", err
	}
	p := licenseFile()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", fmt.Errorf("couldn't save the activation: %v", err)
	}
	if err := os.WriteFile(p, []byte(license.Format(body)+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("couldn't save the activation: %v", err)
	}
	return body, nil
}

func deactivate() error {
	err := os.Remove(licenseFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// ---------- Command-line license tools (used by the Mac app and tests) ----------

type licenseStatus struct {
	OK        bool   `json:"ok"`
	Activated bool   `json:"activated"`
	Key       string `json:"key,omitempty"` // masked
	Error     string `json:"error,omitempty"`
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
}

func activateMain(key string) {
	attachConsole()
	body, err := activateKey(key)
	if err != nil {
		printJSON(licenseStatus{OK: false, Error: err.Error()})
		os.Exit(1)
	}
	printJSON(licenseStatus{OK: true, Activated: true, Key: license.Mask(body)})
}

func licenseMain() {
	attachConsole()
	body, ok := currentLicense()
	st := licenseStatus{OK: true, Activated: ok}
	if ok {
		st.Key = license.Mask(body)
	}
	printJSON(st)
}

func deactivateMain() {
	attachConsole()
	if err := deactivate(); err != nil {
		printJSON(licenseStatus{OK: false, Error: err.Error()})
		os.Exit(1)
	}
	printJSON(licenseStatus{OK: true, Activated: false})
}

func maskedKey(body string) string { return license.Mask(body) }
