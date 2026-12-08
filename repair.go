package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---------- Loading (the "unpack test") ----------

type loadResult struct {
	Raw     int
	Data    []byte
	Gzipped bool
	Problem string // set when the file itself is damaged or not a Live Set
	Kind    string
}

func isAllZero(b []byte) bool {
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}

func loadALS(path string) (*loadResult, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lr := &loadResult{Raw: len(raw)}
	switch {
	case len(raw) == 0:
		lr.Kind = "empty"
		lr.Problem = "The file is completely empty (0 bytes). The save never finished, so there is nothing inside to repair."
		return lr, nil
	case isAllZero(raw):
		lr.Kind = "zeros"
		lr.Problem = "The file is filled with blank data (all zeros). This usually happens when the computer crashed or lost power while saving. There is nothing inside to repair."
		return lr, nil
	}
	if len(raw) >= 2 && raw[0] == 0x1f && raw[1] == 0x8b {
		lr.Gzipped = true
		zr, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			lr.Kind = "gzip"
			lr.Problem = "The file's compression header is damaged, so it can't be unpacked."
			return lr, nil
		}
		data, err := io.ReadAll(zr)
		if err != nil {
			lr.Kind = "truncated"
			lr.Data = data
			lr.Problem = fmt.Sprintf("The file is damaged partway through - only %s of it could be unpacked. This usually means the save was interrupted or the file didn't copy completely.", humanBytes(int64(len(data))))
			return lr, nil
		}
		lr.Data = data
		return lr, nil
	}
	trimmed := bytes.TrimLeft(raw, "\xef\xbb\xbf \t\r\n")
	if bytes.HasPrefix(trimmed, []byte("<?xml")) || bytes.HasPrefix(trimmed, []byte("<Ableton")) {
		lr.Data = raw
		return lr, nil
	}
	lr.Kind = "notals"
	lr.Problem = "This doesn't look like an Ableton Live Set (.als). Live Sets start with a special signature, and this file doesn't have it."
	return lr, nil
}

// ---------- Planning the repair ----------

type Edit struct {
	Start, End int
	New        []byte
}

type RepairPlan struct {
	Edits   []Edit
	Changes []string
	Notes   []string
}

func planRepairs(data []byte, a *Analysis) (*RepairPlan, error) {
	plan := &RepairPlan{}
	add := func(start, end int, attr, newVal string) error {
		vs, ve, ok := attrValueSpan(data, start, end, attr)
		if !ok {
			return fmt.Errorf("couldn't find %s in the tag at byte %d", attr, start)
		}
		plan.Edits = append(plan.Edits, Edit{vs, ve, []byte(newVal)})
		return nil
	}

	// 1. Duplicate list IDs: keep one, give the others an unused ID in the same list.
	nextFree := map[int]int{}
	used := map[int]map[string]bool{}
	for _, ld := range a.ListDups {
		if _, ok := nextFree[ld.ParentStart]; !ok {
			mx := -1
			u := map[string]bool{}
			for _, id := range ld.ListIDs {
				u[id] = true
				if v, err := strconv.Atoi(id); err == nil && v > mx {
					mx = v
				}
			}
			nextFree[ld.ParentStart], used[ld.ParentStart] = mx+1, u
		}
		keep := 0
		if ld.ParentTag == "Tracks" { // keep a group track's ID: tracks inside the group point at it
			for i, it := range ld.Items {
				if it.Tag == "GroupTrack" {
					keep = i
					break
				}
			}
		}
		for i, it := range ld.Items {
			if i == keep {
				continue
			}
			nf := nextFree[ld.ParentStart]
			for used[ld.ParentStart][strconv.Itoa(nf)] {
				nf++
			}
			newID := strconv.Itoa(nf)
			used[ld.ParentStart][newID] = true
			nextFree[ld.ParentStart] = nf + 1
			if err := add(it.Start, it.End, "Id", newID); err != nil {
				return nil, err
			}
			if it.Name == "" && ld.Items[keep].Name == "" && it.Tag == ld.Items[keep].Tag {
				plan.Changes = append(plan.Changes, fmt.Sprintf("%s: gave one of the %ss that shared ID %s a new ID (%s -> %s).",
					listWhere(ld), friendlyTag(it.Tag), ld.ID, ld.ID, newID))
			} else {
				plan.Changes = append(plan.Changes, fmt.Sprintf("%s: gave the %s a new ID (%s -> %s). It shared ID %s with the %s.",
					listWhere(ld), describeItem(it), ld.ID, newID, ld.ID, describeItem(ld.Items[keep])))
			}
			if ld.ParentTag == "Tracks" {
				plan.Notes = append(plan.Notes, fmt.Sprintf("The %s got a new internal ID. If another track's \"Audio From\", \"Audio To\" or \"MIDI From\" was set to it, double-check that routing.", describeItem(it)))
				if it.Tag == "GroupTrack" {
					plan.Notes = append(plan.Notes, fmt.Sprintf("The %s is a group. Check that the right tracks are still inside it.", describeItem(it)))
				}
			}
		}
	}

	// 2. Duplicate note IDs: keep the first note, give the others fresh IDs,
	//    and move the clip's next-note-ID counter past them.
	for _, cp := range a.ClipProblems {
		c := cp.Clip
		next := cp.MaxID + 1
		if c.HasNext && c.NextVal > next {
			next = c.NextVal
		}
		for _, g := range cp.Dups {
			for _, nr := range g.Notes[1:] {
				if err := add(nr.Start, nr.End, "NoteId", strconv.Itoa(next)); err != nil {
					return nil, err
				}
				plan.Changes = append(plan.Changes, fmt.Sprintf("%s: the %s note now has note ID %d (it shared ID %s with the %s note).",
					clipWhere(c), noteName(nr.Key), next, g.ID, noteName(g.Notes[0].Key)))
				next++
			}
		}
		if c.HasNext && c.NextVal != next {
			if err := add(c.NextStart, c.NextEnd, "Value", strconv.Itoa(next)); err != nil {
				return nil, err
			}
			plan.Changes = append(plan.Changes, fmt.Sprintf("%s: moved the clip's next-note-ID counter from %d to %d.", clipWhere(c), c.NextVal, next))
		}
	}

	// 3. Live's next-free automation ID counter.
	if a.PointeeBehind() {
		nv := a.PointeeMax + 1
		if err := add(a.NextPStart, a.NextPEnd, "Value", strconv.Itoa(nv)); err != nil {
			return nil, err
		}
		plan.Changes = append(plan.Changes, fmt.Sprintf("Moved Live's next-free automation ID counter from %d to %d.", a.NextPointee, nv))
	}

	sort.Slice(plan.Edits, func(i, j int) bool { return plan.Edits[i].Start < plan.Edits[j].Start })
	for i := 1; i < len(plan.Edits); i++ {
		if plan.Edits[i].Start < plan.Edits[i-1].End {
			return nil, errors.New("two repairs overlap")
		}
	}
	return plan, nil
}

func applyEdits(data []byte, edits []Edit) []byte {
	var out bytes.Buffer
	out.Grow(len(data) + 16*len(edits))
	prev := 0
	for _, e := range edits {
		out.Write(data[prev:e.Start])
		out.Write(e.New)
		prev = e.End
	}
	out.Write(data[prev:])
	return out.Bytes()
}

// Number of distinct lines touched by the edits.
func changedLines(data []byte, edits []Edit) int {
	lines := map[int]bool{}
	line, pos := 1, 0
	for _, e := range edits {
		line += bytes.Count(data[pos:e.Start], []byte{'\n'})
		pos = e.Start
		lines[line] = true
	}
	return len(lines)
}

// Confirms that everything outside the edits is byte-for-byte identical.
func onlyEditsDiffer(orig, fixed []byte, edits []Edit) bool {
	po, pf := 0, 0
	for _, e := range edits {
		seg := e.Start - po
		if pf+seg > len(fixed) || !bytes.Equal(orig[po:e.Start], fixed[pf:pf+seg]) {
			return false
		}
		pf += seg
		if pf+len(e.New) > len(fixed) || !bytes.Equal(fixed[pf:pf+len(e.New)], e.New) {
			return false
		}
		pf += len(e.New)
		po = e.End
	}
	return bytes.Equal(orig[po:], fixed[pf:])
}

func writeALS(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	zw, _ := gzip.NewWriterLevel(f, gzip.DefaultCompression)
	_, err = zw.Write(data)
	if err == nil {
		err = zw.Close()
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func uniquePath(dir, stem, ext string) string {
	p := filepath.Join(dir, stem+ext)
	for i := 2; ; i++ {
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			return p
		}
		p = filepath.Join(dir, fmt.Sprintf("%s %d%s", stem, i, ext))
	}
}

// ---------- Backups ----------

type BackupInfo struct {
	Name, Path string
	Saved      time.Time
	State      string // clean, problem, damaged
	Detail     string
	Fixable    bool // has problems, but only ones Banger Saver can repair
}

func listBackups(alsPath string) []BackupInfo {
	dir := filepath.Dir(alsPath)
	if strings.EqualFold(filepath.Base(dir), "Backup") {
		return nil
	}
	bdir := filepath.Join(dir, "Backup")
	entries, err := os.ReadDir(bdir)
	if err != nil {
		return nil
	}
	base := filepath.Base(alsPath)
	song := strings.TrimSuffix(base, filepath.Ext(base))
	prefix := strings.ToLower(song + " [")
	var out []BackupInfo
	for _, e := range entries {
		n := e.Name()
		ln := strings.ToLower(n)
		if e.IsDir() || !strings.HasPrefix(ln, prefix) || !strings.HasSuffix(ln, "].als") {
			continue
		}
		bi := BackupInfo{Name: n, Path: filepath.Join(bdir, n)}
		if info, err := e.Info(); err == nil {
			bi.Saved = info.ModTime()
		}
		out = append(out, bi)
	}
	// Backup names end in "[YYYY-MM-DD HHMMSS]", which sorts in time order.
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func checkBackup(b *BackupInfo) {
	lr, err := loadALS(b.Path)
	if err != nil {
		b.State, b.Detail = "damaged", "can't be read"
		return
	}
	if lr.Problem != "" {
		b.State, b.Detail = "damaged", "damaged file"
		return
	}
	a := analyze(lr.Data)
	switch {
	case a.ParseErr != nil || a.RootTag != "Ableton":
		b.State, b.Detail = "damaged", "damaged inside"
	case a.Serious() > 0:
		b.State, b.Detail = "problem", problemSummary(a)
		b.Fixable = a.Unfixable() == 0
		if b.Fixable {
			b.Detail += " (Banger Saver can fix this)"
		}
	default:
		b.State, b.Detail = "clean", "clean"
	}
}

func problemSummary(a *Analysis) string {
	var parts []string
	if n := len(a.ListDups); n > 0 {
		parts = append(parts, plural(n, "duplicate list ID", "duplicate list IDs"))
	}
	if n := a.NoteDupClips(); n > 0 {
		parts = append(parts, plural(n, "clip with duplicate note IDs", "clips with duplicate note IDs"))
	}
	if n := len(a.PointeeDups); n > 0 {
		parts = append(parts, plural(n, "duplicate automation ID", "duplicate automation IDs"))
	}
	if a.PointeeBehind() {
		parts = append(parts, "automation ID counter behind")
	}
	return strings.Join(parts, ", ")
}

// ---------- Friendly descriptions ----------

var friendlyTags = map[string]string{
	"AudioTrack": "audio track", "MidiTrack": "MIDI track", "GroupTrack": "group track", "ReturnTrack": "return track",
	"AudioClip": "audio clip", "MidiClip": "MIDI clip", "Scene": "scene", "Locator": "locator", "ClipSlot": "clip slot",
	"KeyTrack": "note row", "AutomationEnvelope": "automation envelope", "AutomationLane": "automation lane",
	"WarpMarker": "warp marker", "PluginDevice": "plug-in", "TrackSendHolder": "send", "GroupTrackSlot": "group slot",
}

func friendlyTag(tag string) string {
	if f := friendlyTags[tag]; f != "" {
		return f
	}
	return tag
}

// "the MIDI track "tight drums" and the MIDI track "87 - midi" both use ID 430"
// or, for unnamed items, "2 scenes share ID 1".
func describeListGroup(items []listItem, id string) string {
	sameUnnamed := true
	for _, it := range items {
		if it.Name != "" || it.Tag != items[0].Tag {
			sameUnnamed = false
			break
		}
	}
	if sameUnnamed {
		return fmt.Sprintf("%d %ss share ID %s", len(items), friendlyTag(items[0].Tag), id)
	}
	names := make([]string, len(items))
	for i, it := range items {
		names[i] = "the " + describeItem(it)
	}
	verb := "all use"
	if len(items) == 2 {
		verb = "both use"
	}
	return fmt.Sprintf("%s %s ID %s", joinAnd(names), verb, id)
}

// "notes C#1 and A1 share note ID 15" or "two C0 notes share note ID 5"
func describeNoteGroup(g DupGroup) string {
	names := make([]string, len(g.Notes))
	same := true
	for i, nr := range g.Notes {
		names[i] = noteName(nr.Key)
		if names[i] != names[0] {
			same = false
		}
	}
	if same {
		count := map[int]string{2: "two", 3: "three", 4: "four"}[len(names)]
		if count == "" {
			count = strconv.Itoa(len(names))
		}
		return fmt.Sprintf("%s %s notes share note ID %s", count, names[0], g.ID)
	}
	return fmt.Sprintf("notes %s share note ID %s", joinAnd(names), g.ID)
}

func describeItem(it listItem) string {
	f := friendlyTag(it.Tag)
	if it.Name != "" {
		return fmt.Sprintf("%s \"%s\"", f, it.Name)
	}
	return f
}

func listWhere(ld ListDup) string {
	switch {
	case ld.ParentTag == "Tracks":
		return "Track list"
	case ld.Context != "":
		return fmt.Sprintf("Track \"%s\" (%s list)", ld.Context, ld.ParentTag)
	default:
		return ld.ParentTag + " list"
	}
}

func clipWhere(c *ClipInfo) string {
	tn := "(unnamed track)"
	if c.Track != nil && c.Track.Name != "" {
		tn = c.Track.Name
	}
	loc := "Session View clip"
	if c.Arrangement {
		loc = "clip at " + barOf(c.Time)
	}
	if c.Name != "" {
		loc += fmt.Sprintf(" \"%s\"", c.Name)
	}
	return fmt.Sprintf("Track \"%s\", %s", tn, loc)
}

func barOf(t string) string {
	f, err := strconv.ParseFloat(t, 64)
	if err != nil || f < 0 {
		return "an unknown position"
	}
	return fmt.Sprintf("bar %d", int(math.Floor(f/4))+1)
}

var noteNames = []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// Ableton naming: middle C (MIDI 60) = C3.
func noteName(k int) string {
	if k < 0 || k > 127 {
		return "unknown-pitch"
	}
	return noteNames[k%12] + strconv.Itoa(k/12-2)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func humanBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d bytes", n)
	}
}

func commas(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}

func when(t time.Time) string {
	if t.IsZero() {
		return "unknown time"
	}
	return t.Format("Jan 2, 3:04 PM")
}
