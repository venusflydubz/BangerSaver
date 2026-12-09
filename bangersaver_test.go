package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bangersaver/internal/fixtures"
	"bangersaver/internal/license"
)

func analyzeXML(t *testing.T, xml string) *Analysis {
	t.Helper()
	a := analyze([]byte(xml))
	if a.ParseErr != nil {
		t.Fatalf("parse error: %v", a.ParseErr)
	}
	return a
}

// repairAndRecheck runs the repair, then the same checks again on the result.
func repairAndRecheck(t *testing.T, xml string, a *Analysis) (*RepairPlan, []byte, *Analysis) {
	t.Helper()
	plan, err := planRepairs([]byte(xml), a)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	fixed := applyEdits([]byte(xml), plan.Edits)
	if !onlyEditsDiffer([]byte(xml), fixed, plan.Edits) {
		t.Fatal("something besides the planned edits changed")
	}
	after := analyzeXML(t, string(fixed))
	if after.Fixable() != 0 || after.Serious() != 0 {
		t.Fatalf("problems left after repair: fixable=%d serious=%d", after.Fixable(), after.Serious())
	}
	if len(after.Tracks) != len(a.Tracks) || after.Notes != a.Notes || after.MidiClips != a.MidiClips || after.PointeeIDs != a.PointeeIDs {
		t.Fatal("track / note / clip / automation counts changed")
	}
	return plan, fixed, after
}

func TestHealthySetHasNoProblems(t *testing.T) {
	a := analyzeXML(t, fixtures.LiveSetXML(fixtures.Options{}))
	if a.Serious() != 0 || a.Fixable() != 0 || len(a.Layout) != 0 {
		t.Fatalf("healthy set reported problems: %+v", a)
	}
	if len(a.Tracks) != 5 || a.Returns != 1 || a.Scenes != 3 || a.MidiClips != 1 || a.Notes != 6 {
		t.Fatalf("unexpected counts: tracks=%d returns=%d scenes=%d clips=%d notes=%d", len(a.Tracks), a.Returns, a.Scenes, a.MidiClips, a.Notes)
	}
	if a.Creator != "Ableton Live 12.4.16" {
		t.Fatalf("creator = %q", a.Creator)
	}
}

// The exact fault found in VIBRATE.als: C#1 and A1 share note ID 15, counter at 18.
func TestDuplicateNoteIDsLikeVibrate(t *testing.T) {
	xml := fixtures.LiveSetXML(fixtures.Options{DupNote: true})
	a := analyzeXML(t, xml)
	if a.NoteDupClips() != 1 || len(a.ListDups) != 0 {
		t.Fatalf("want 1 clip with duplicate notes, got %d (list dups %d)", a.NoteDupClips(), len(a.ListDups))
	}
	cp := a.ClipProblems[0]
	if got := describeNoteGroup(cp.Dups[0]); got != "notes C#1 and A1 share note ID 15" {
		t.Fatalf("description = %q", got)
	}
	if got := clipWhere(cp.Clip); got != `Track "18-SHADOW_UKD_bass", clip at bar 85` {
		t.Fatalf("location = %q", got)
	}
	plan, fixed, _ := repairAndRecheck(t, xml, a)
	if len(plan.Edits) != 2 || changedLines([]byte(xml), plan.Edits) != 2 {
		t.Fatalf("want 2 edits on 2 lines, got %d", len(plan.Edits))
	}
	// Same result as the hand repair: the A1 note becomes 18, the counter becomes 19.
	if !bytes.Contains(fixed, []byte(`<MidiNoteEvent Time="9" Duration="0.5" Velocity="100" OffVelocity="64" NoteId="18" />`)) ||
		!bytes.Contains(fixed, []byte(`<NextId Value="19" />`)) {
		t.Fatal("repair didn't match the hand repair of VIBRATE.als")
	}
}

// The fault from the forum post: two tracks with the same ID.
func TestDuplicateTrackIDs(t *testing.T) {
	xml := fixtures.LiveSetXML(fixtures.Options{DupTrack: true})
	a := analyzeXML(t, xml)
	if len(a.ListDups) != 1 || a.ListDups[0].ParentTag != "Tracks" || a.ListDups[0].ID != "430" {
		t.Fatalf("want one duplicate track ID 430, got %+v", a.ListDups)
	}
	if got := describeListGroup(a.ListDups[0].Items, "430"); got != `the MIDI track "tight drums" and the MIDI track "87 - midi" both use ID 430` {
		t.Fatalf("description = %q", got)
	}
	plan, _, after := repairAndRecheck(t, xml, a)
	if len(plan.Edits) != 1 {
		t.Fatalf("want 1 edit, got %d", len(plan.Edits))
	}
	// Nothing deleted: the forum fix deleted a track, Banger Saver renumbers it.
	if len(after.Tracks) != 5 {
		t.Fatalf("tracks = %d", len(after.Tracks))
	}
}

func TestAutomationCounterBehind(t *testing.T) {
	xml := fixtures.LiveSetXML(fixtures.Options{PointeeLow: true})
	a := analyzeXML(t, xml)
	if !a.PointeeBehind() {
		t.Fatal("counter problem not found")
	}
	repairAndRecheck(t, xml, a)
}

func TestDuplicateAutomationIDIsReportedNotFixed(t *testing.T) {
	a := analyzeXML(t, fixtures.LiveSetXML(fixtures.Options{DupPointee: true}))
	if a.Unfixable() != 1 || a.Fixable() != 0 {
		t.Fatalf("unfixable=%d fixable=%d", a.Unfixable(), a.Fixable())
	}
}

func TestDamagedFiles(t *testing.T) {
	dir := t.TempDir()
	full := fixtures.LiveSet(fixtures.Options{})
	cases := map[string][]byte{
		"cut.als":   full[:len(full)/2],
		"empty.als": {},
		"zeros.als": make([]byte, 1000),
		"text.als":  []byte("hello"),
	}
	want := map[string]string{"cut.als": "truncated", "empty.als": "empty", "zeros.als": "zeros", "text.als": "notals"}
	for name, data := range cases {
		p := filepath.Join(dir, name)
		os.WriteFile(p, data, 0o644)
		lr, err := loadALS(p)
		if err != nil {
			t.Fatal(err)
		}
		if lr.Kind != want[name] {
			t.Errorf("%s: kind = %q, want %q", name, lr.Kind, want[name])
		}
	}
	// Compressed fine, but the XML inside is cut off.
	xml := fixtures.LiveSetXML(fixtures.Options{})
	if a := analyze([]byte(xml[:len(xml)*2/3])); a.ParseErr == nil {
		t.Error("cut-off XML wasn't detected")
	}
}

func TestPlainXMLFileIsAccepted(t *testing.T) {
	p := filepath.Join(t.TempDir(), "plain.als")
	os.WriteFile(p, []byte(fixtures.LiveSetXML(fixtures.Options{DupNote: true})), 0o644)
	lr, err := loadALS(p)
	if err != nil || lr.Problem != "" {
		t.Fatalf("plain XML rejected: %v %q", err, lr.Problem)
	}
}

// Full run, like double-clicking: original untouched, _fixed file written and
// verified, report written, newest clean backup found.
func TestEndToEndWithBackups(t *testing.T) {
	dir := t.TempDir()
	if err := fixtures.WriteAll(dir); err != nil {
		t.Fatal(err)
	}
	song := filepath.Join(dir, "Song Project", "Song.als")
	before, _ := os.ReadFile(song)

	o := &out{}
	res := processFile(o, song)
	if res.Status != "fixed" {
		t.Fatalf("status = %q", res.Status)
	}
	if res.CleanBackup != "Song [2026-01-05 100000].als" {
		t.Fatalf("clean backup = %q", res.CleanBackup)
	}
	after, _ := os.ReadFile(song)
	if !bytes.Equal(before, after) {
		t.Fatal("original file was changed")
	}
	if filepath.Base(res.FixedPath) != "Song_fixed.als" {
		t.Fatalf("fixed path = %q", res.FixedPath)
	}
	if _, err := os.Stat(filepath.Join(dir, "Song Project", "Banger Saver report - Song.txt")); err != nil {
		t.Fatal("report not written")
	}
	// Running again never overwrites the first _fixed file.
	res2 := processFile(o, song)
	if filepath.Base(res2.FixedPath) != "Song_fixed 2.als" {
		t.Fatalf("second fixed path = %q", res2.FixedPath)
	}
	// And the fixed file checks out clean.
	if r := processFile(o, res.FixedPath); r.Status != "healthy" {
		t.Fatalf("fixed file status = %q", r.Status)
	}
}

func TestBrokenFolder(t *testing.T) {
	dir := t.TempDir()
	fixtures.WriteAll(dir)
	want := map[string]string{
		"Healthy.als": "healthy", "Dup Track.als": "fixed", "Counter Low.als": "fixed",
		"Dup Automation.als": "unfixable", "Cut Off.als": "damaged", "Empty.als": "damaged",
		"Zeros.als": "damaged", "Not Ableton.als": "notals",
	}
	o := &out{}
	files, _ := expandInputs(o, []string{filepath.Join(dir, "Broken")})
	if len(files) != len(want) {
		t.Fatalf("found %d files", len(files))
	}
	for _, f := range files {
		if got := processFile(o, f).Status; got != want[filepath.Base(f)] {
			t.Errorf("%s: status %q, want %q", filepath.Base(f), got, want[filepath.Base(f)])
		}
	}
}

func TestTypedPaths(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "My Song.als")
	os.WriteFile(p, []byte("x"), 0o644)
	if got := parseTypedPaths(`"` + p + `"`); len(got) != 1 || got[0] != p {
		t.Fatalf("quoted path: %q", got)
	}
	if os.PathSeparator == '/' {
		escaped := strings.ReplaceAll(p, " ", `\ `) + " "
		if got := parseTypedPaths(escaped); len(got) != 1 || got[0] != p {
			t.Fatalf("Mac-style escaped path: %q", got)
		}
		if got := splitShellWords(`/a\ b/c.als "/d e/f.als"`); len(got) != 2 || got[0] != "/a b/c.als" || got[1] != "/d e/f.als" {
			t.Fatalf("two paths: %q", got)
		}
	}
}

// ---------- Serial keys ----------

func TestKeyNormalize(t *testing.T) {
	want := "ABCD2345EFGH6789"
	for _, in := range []string{"BSVR-ABCD-2345-EFGH-6789", "bsvr abcd 2345 efgh 6789", "ABCD2345EFGH6789", " abcd-2345-efgh-6789 "} {
		if got, ok := license.Normalize(in); !ok || got != want {
			t.Errorf("Normalize(%q) = %q, %v", in, got, ok)
		}
	}
	// O, I and L are read as 0, 1, 1.
	if got, _ := license.Normalize("BSVR-OOOO-IIII-LLLL-0000"); got != "0000111111110000" {
		t.Errorf("typo mapping: %q", got)
	}
	for _, bad := range []string{"", "BSVR-1234", "BSVR-ABCD-2345-EFGH-6789-XXXX", "hello world"} {
		if _, ok := license.Normalize(bad); ok {
			t.Errorf("Normalize(%q) should fail", bad)
		}
	}
	if license.Format(want) != "BSVR-ABCD-2345-EFGH-6789" || license.Mask(want) != "BSVR-****-****-****-6789" {
		t.Error("Format/Mask")
	}
}

func TestBuiltInKeyList(t *testing.T) {
	if len(validKeys) < 100000 {
		t.Fatalf("only %d key fingerprints built in", len(validKeys))
	}
	for i := 1; i < len(validKeys); i++ {
		if bytes.Compare(validKeys[i][:], validKeys[i-1][:]) <= 0 {
			t.Fatal("fingerprints not sorted/unique")
		}
	}
	// The CI test key must never work in a release build.
	if _, err := checkKey("BSVR-TEST-0000-0000-0001"); err != errKeyUnknown {
		t.Fatalf("release build accepts the CI test key: %v", err)
	}
}

func TestActivation(t *testing.T) {
	t.Setenv("BANGERSAVER_LICENSE_DIR", t.TempDir())
	body := "K7M2Q9XZ4H8RTW3N"
	saved := validKeys
	defer func() { validKeys = saved }()
	validKeys = append(license.Set{}, saved...)
	validKeys.Add(license.Hash(body))

	if _, ok := currentLicense(); ok {
		t.Fatal("activated before entering a key")
	}
	if _, err := activateKey("BSVR-1234"); err != errKeyFormat {
		t.Fatalf("short key: %v", err)
	}
	if _, err := activateKey("BSVR-ZZZZ-ZZZZ-ZZZZ-ZZZZ"); err != errKeyUnknown {
		t.Fatalf("unknown key: %v", err)
	}
	if _, err := activateKey("bsvr k7m2 q9xz 4h8r tw3n"); err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
	if got, ok := currentLicense(); !ok || got != body {
		t.Fatal("activation not remembered")
	}
	// A tampered license file is not accepted.
	os.WriteFile(licenseFile(), []byte("BSVR-ZZZZ-ZZZZ-ZZZZ-ZZZZ"), 0o600)
	if _, ok := currentLicense(); ok {
		t.Fatal("tampered license accepted")
	}
	deactivate()
	if _, ok := currentLicense(); ok {
		t.Fatal("still activated after deactivate")
	}
}
