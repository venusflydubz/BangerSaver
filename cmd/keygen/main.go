// keygen makes a new batch of Banger Saver serial keys.
//
//	go run ./cmd/keygen -n 100000 -batch sale-001 -out ../private-keys
//	go run ./cmd/keygen -verify ../private-keys/sale-001.txt   (checks every key works)
//
// It writes the keys to <out>/<batch>.txt and <out>/<batch>.csv.
// KEEP THOSE FILES PRIVATE AND NEVER COMMIT THEM: they are the only copy of the keys.
//
// It adds the keys' fingerprints to res/license/keys.bin (that is what the app
// checks keys against) and logs the batch in res/license/batches.txt.
// Rebuild and ship the app afterwards so it accepts the new keys.
package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"bangersaver/internal/license"
)

func main() {
	n := flag.Int("n", 0, "how many keys to make")
	batch := flag.String("batch", "", "batch name, e.g. sale-001 or test")
	outDir := flag.String("out", "", "private folder for the plain keys (outside the repo)")
	keysBin := flag.String("keys", "res/license/keys.bin", "fingerprint file built into the app")
	verify := flag.String("verify", "", "check that every key in this file is accepted by the app")
	flag.Parse()
	if *verify != "" {
		verifyFile(*verify, *keysBin)
		return
	}
	if *n <= 0 || *batch == "" || *outDir == "" {
		flag.Usage()
		os.Exit(2)
	}

	existing := license.Set{}
	if b, err := os.ReadFile(*keysBin); err == nil {
		existing = license.Decode(b)
	}
	seen := map[license.Fingerprint]bool{}
	for _, h := range existing {
		seen[h] = true
	}

	// Random key bodies; duplicates (practically impossible) are dropped below.
	bodies := make([]string, 0, *n)
	buf := make([]byte, license.BodyLen)
	for len(bodies) < *n {
		if _, err := rand.Read(buf); err != nil {
			fail(err)
		}
		var b strings.Builder
		for _, c := range buf {
			b.WriteByte(license.Alphabet[c&31]) // 256 is a multiple of 32: every character equally likely
		}
		bodies = append(bodies, b.String())
	}

	// Fingerprints are deliberately slow, so work them out on every CPU core.
	fps := make([]license.Fingerprint, len(bodies))
	var wg sync.WaitGroup
	workers := runtime.NumCPU()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w; i < len(bodies); i += workers {
				fps[i] = license.Hash(bodies[i])
			}
		}(w)
	}
	wg.Wait()

	keys := make([]string, 0, *n)
	hashes := make([]license.Fingerprint, 0, *n)
	for i, body := range bodies {
		if seen[fps[i]] {
			continue
		}
		seen[fps[i]] = true
		keys = append(keys, license.Format(body))
		hashes = append(hashes, fps[i])
	}

	if err := os.MkdirAll(*outDir, 0o700); err != nil {
		fail(err)
	}
	txt := filepath.Join(*outDir, *batch+".txt")
	csv := filepath.Join(*outDir, *batch+".csv")
	if _, err := os.Stat(txt); err == nil {
		fail(fmt.Errorf("%s already exists - pick a new batch name", txt))
	}
	if err := os.WriteFile(txt, []byte(strings.Join(keys, "\r\n")+"\r\n"), 0o600); err != nil {
		fail(err)
	}
	if err := os.WriteFile(csv, []byte("license_key\r\n"+strings.Join(keys, "\r\n")+"\r\n"), 0o600); err != nil {
		fail(err)
	}

	existing.Add(hashes...)
	if err := os.WriteFile(*keysBin, existing.Encode(), 0o644); err != nil {
		fail(err)
	}
	logLine := fmt.Sprintf("%-10s %7d keys  made %s\n", *batch, len(keys), time.Now().Format("2006-01-02"))
	f, err := os.OpenFile(filepath.Join(filepath.Dir(*keysBin), "batches.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		f.WriteString(logLine)
		f.Close()
	}
	fmt.Printf("Made %d keys in batch %q.\n  keys (PRIVATE): %s\n                  %s\n  app now accepts %d keys in total\n", len(keys), *batch, txt, csv, len(existing))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "keygen:", err)
	os.Exit(1)
}

func verifyFile(path, keysBin string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fail(err)
	}
	b, err := os.ReadFile(keysBin)
	if err != nil {
		fail(err)
	}
	set := license.Decode(b)
	var keys []string
	for _, line := range strings.Split(string(data), "\n") {
		if body, ok := license.Normalize(strings.TrimSpace(line)); ok {
			keys = append(keys, body)
		}
	}
	bad := make([]bool, len(keys))
	var wg sync.WaitGroup
	workers := runtime.NumCPU()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w; i < len(keys); i += workers {
				bad[i] = !set.Contains(license.Hash(keys[i]))
			}
		}(w)
	}
	wg.Wait()
	n := 0
	for i, x := range bad {
		if x {
			n++
			if n <= 10 {
				fmt.Println("  NOT accepted:", license.Format(keys[i]))
			}
		}
	}
	fmt.Printf("%d keys checked, %d accepted, %d not accepted\n", len(keys), len(keys)-n, n)
	if n > 0 {
		os.Exit(1)
	}
}
