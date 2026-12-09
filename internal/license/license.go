// Package license handles Banger Saver serial keys.
//
// Keys look like BSVR-XXXX-XXXX-XXXX-XXXX: 16 random characters (80 bits) from
// Crockford's base32 alphabet, which leaves out I, L, O and U so keys are easy
// to read and type.
//
// The app never contains the keys themselves. It contains a sorted list of
// fingerprints (a slow, one-way hash of each key), so it can check a key
// offline, but nobody can read or work out valid keys from the app.
package license

import (
	"bytes"
	"crypto/sha256"
	"sort"
	"strings"
)

const (
	Prefix   = "BSVR"
	Alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ" // Crockford base32: no I, L, O, U
	BodyLen  = 16
	pepper   = "banger-saver-license-v1:"
)

// Normalize turns whatever the user typed or pasted into the 16-character key
// body. Dashes, spaces and the BSVR prefix are optional; lower case is fine;
// O is read as 0 and I/L as 1 (common typing mistakes).
func Normalize(s string) (string, bool) {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		switch r {
		case 'O':
			r = '0'
		case 'I', 'L':
			r = '1'
		}
		if strings.ContainsRune(Alphabet, r) {
			b.WriteRune(r)
		}
	}
	body := b.String()
	if len(body) == BodyLen+len(Prefix) && strings.HasPrefix(body, Prefix) {
		body = body[len(Prefix):]
	}
	if len(body) != BodyLen {
		return "", false
	}
	return body, true
}

// Format returns the key the way it is printed: BSVR-XXXX-XXXX-XXXX-XXXX.
func Format(body string) string {
	if len(body) != BodyLen {
		return body
	}
	return Prefix + "-" + body[0:4] + "-" + body[4:8] + "-" + body[8:12] + "-" + body[12:16]
}

// Mask hides all but the last group: BSVR-****-****-****-7KQ2.
func Mask(body string) string {
	if len(body) != BodyLen {
		return ""
	}
	return Prefix + "-****-****-****-" + body[12:16]
}

// Rounds of SHA-256 per fingerprint. Checking one key takes a few
// milliseconds, but it makes guessing keys from the built-in list hopeless.
const rounds = 20000

// Size of one fingerprint in bytes.
const FingerprintSize = 16

type Fingerprint [FingerprintSize]byte

// Hash is the fingerprint stored in the app for a key.
func Hash(body string) Fingerprint {
	h := sha256.Sum256([]byte(pepper + body))
	for i := 1; i < rounds; i++ {
		h = sha256.Sum256(h[:])
	}
	var f Fingerprint
	copy(f[:], h[:])
	return f
}

// Set is a sorted list of key fingerprints.
type Set []Fingerprint

func Decode(b []byte) Set {
	s := make(Set, 0, len(b)/FingerprintSize)
	for i := 0; i+FingerprintSize <= len(b); i += FingerprintSize {
		var f Fingerprint
		copy(f[:], b[i:])
		s = append(s, f)
	}
	s.sortUnique()
	return s
}

func (s Set) Encode() []byte {
	b := make([]byte, 0, FingerprintSize*len(s))
	for _, f := range s {
		b = append(b, f[:]...)
	}
	return b
}

func (s *Set) Add(f ...Fingerprint) {
	*s = append(*s, f...)
	s.sortUnique()
}

func (s *Set) sortUnique() {
	v := *s
	sort.Slice(v, func(i, j int) bool { return bytes.Compare(v[i][:], v[j][:]) < 0 })
	out := v[:0]
	for i, x := range v {
		if i == 0 || x != v[i-1] {
			out = append(out, x)
		}
	}
	*s = out
}

func (s Set) Contains(f Fingerprint) bool {
	i := sort.Search(len(s), func(i int) bool { return bytes.Compare(s[i][:], f[:]) >= 0 })
	return i < len(s) && s[i] == f
}
