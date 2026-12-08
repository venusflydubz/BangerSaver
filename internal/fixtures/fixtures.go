// Package fixtures builds small, fake Ableton Live Sets for testing Banger Saver.
// They copy the structure of real Live 12 sets (tracks, sends, clip slots,
// arrangement MIDI clips, automation IDs) and can carry each kind of fault
// Banger Saver knows about. No real music is used.
package fixtures

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Options struct {
	DupNote    bool // two notes in one MIDI clip share an ID (the VIBRATE.als fault)
	DupTrack   bool // two tracks share an ID (the classic "Non-unique list ids")
	PointeeLow bool // Live's NextPointeeId is below the highest automation ID
	DupPointee bool // two automation targets share an ID (not auto-fixable)
}

type note struct {
	key, id int
	time    float64
}

// LiveSetXML returns the XML of a small Live Set.
func LiveSetXML(o Options) string {
	var b strings.Builder
	pid := 1000
	firstPointee := 0
	next := func() int {
		pid++
		if firstPointee == 0 {
			firstPointee = pid
		}
		return pid
	}
	const scenes, returns = 3, 1

	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<Ableton MajorVersion="5" MinorVersion="12.0_12402" SchemaChangeCount="1" Creator="Ableton Live 12.4.16" Revision="">` + "\n")
	b.WriteString("\t<LiveSet>\n")
	nextIdx := b.Len()
	b.WriteString("\t\t<Tracks>\n")

	// Same pattern as the broken VIBRATE.als clips: C#1 and A1 share note ID 15.
	notes := []note{{26, 11, 12}, {26, 12, 13}, {37, 15, 9.5}, {45, 16, 9}, {48, 13, 4}, {50, 14, 6}}
	if o.DupNote {
		notes[3].id = 15
	}
	bassClip := midiClip(0, 336, notes, 18)

	secondID := 12
	if o.DupTrack {
		secondID = 430
	}
	track(&b, "MidiTrack", 430, "tight drums", scenes, returns, "", next)
	track(&b, "MidiTrack", secondID, "87 - midi", scenes, returns, "", next)
	track(&b, "MidiTrack", 87, "18-SHADOW_UKD_bass", scenes, returns, bassClip, next)
	track(&b, "AudioTrack", 90, "Vocals", scenes, returns, "", next)
	track(&b, "ReturnTrack", 2, "A-Reverb", 0, returns, "", next)
	b.WriteString("\t\t</Tracks>\n")

	b.WriteString("\t\t<Scenes>\n")
	for s := 0; s < scenes; s++ {
		fmt.Fprintf(&b, "\t\t\t<Scene Id=\"%d\">\n\t\t\t\t<Name Value=\"\" />\n\t\t\t</Scene>\n", s)
	}
	b.WriteString("\t\t</Scenes>\n")
	// Master track automation
	at := next()
	if o.DupPointee {
		at = firstPointee
	}
	fmt.Fprintf(&b, "\t\t<MainTrack>\n\t\t\t<Tempo>\n\t\t\t\t<Manual Value=\"140\" />\n\t\t\t\t<AutomationTarget Id=\"%d\">\n\t\t\t\t\t<LockEnvelope Value=\"0\" />\n\t\t\t\t</AutomationTarget>\n\t\t\t</Tempo>\n\t\t</MainTrack>\n", at)
	b.WriteString("\t</LiveSet>\n</Ableton>\n")

	nextVal := pid + 1
	if o.PointeeLow {
		nextVal = 100
	}
	s := b.String()
	return s[:nextIdx] + fmt.Sprintf("\t\t<NextPointeeId Value=\"%d\" />\n", nextVal) + s[nextIdx:]
}

func track(b *strings.Builder, tag string, id int, name string, scenes, returns int, clip string, next func() int) {
	fmt.Fprintf(b, "\t\t\t<%s Id=\"%d\">\n", tag, id)
	fmt.Fprintf(b, "\t\t\t\t<Name>\n\t\t\t\t\t<EffectiveName Value=\"%s\" />\n\t\t\t\t\t<UserName Value=\"%s\" />\n\t\t\t\t</Name>\n", name, name)
	b.WriteString("\t\t\t\t<DeviceChain>\n\t\t\t\t\t<Mixer>\n")
	fmt.Fprintf(b, "\t\t\t\t\t\t<Volume>\n\t\t\t\t\t\t\t<Manual Value=\"1\" />\n\t\t\t\t\t\t\t<AutomationTarget Id=\"%d\">\n\t\t\t\t\t\t\t\t<LockEnvelope Value=\"0\" />\n\t\t\t\t\t\t\t</AutomationTarget>\n\t\t\t\t\t\t\t<ModulationTarget Id=\"%d\">\n\t\t\t\t\t\t\t\t<LockEnvelope Value=\"0\" />\n\t\t\t\t\t\t\t</ModulationTarget>\n\t\t\t\t\t\t</Volume>\n", next(), next())
	b.WriteString("\t\t\t\t\t\t<Sends>\n")
	for r := 0; r < returns; r++ {
		fmt.Fprintf(b, "\t\t\t\t\t\t\t<TrackSendHolder Id=\"%d\">\n\t\t\t\t\t\t\t\t<Send>\n\t\t\t\t\t\t\t\t\t<AutomationTarget Id=\"%d\">\n\t\t\t\t\t\t\t\t\t\t<LockEnvelope Value=\"0\" />\n\t\t\t\t\t\t\t\t\t</AutomationTarget>\n\t\t\t\t\t\t\t\t</Send>\n\t\t\t\t\t\t\t</TrackSendHolder>\n", r, next())
	}
	b.WriteString("\t\t\t\t\t\t</Sends>\n\t\t\t\t\t</Mixer>\n\t\t\t\t\t<MainSequencer>\n\t\t\t\t\t\t<ClipSlotList>\n")
	for s := 0; s < scenes; s++ {
		fmt.Fprintf(b, "\t\t\t\t\t\t\t<ClipSlot Id=\"%d\">\n\t\t\t\t\t\t\t\t<ClipSlot>\n\t\t\t\t\t\t\t\t\t<Value />\n\t\t\t\t\t\t\t\t</ClipSlot>\n\t\t\t\t\t\t\t</ClipSlot>\n", s)
	}
	b.WriteString("\t\t\t\t\t\t</ClipSlotList>\n\t\t\t\t\t\t<ClipTimeable>\n\t\t\t\t\t\t\t<ArrangerAutomation>\n\t\t\t\t\t\t\t\t<Events>\n")
	b.WriteString(clip)
	b.WriteString("\t\t\t\t\t\t\t\t</Events>\n\t\t\t\t\t\t\t</ArrangerAutomation>\n\t\t\t\t\t\t</ClipTimeable>\n\t\t\t\t\t</MainSequencer>\n\t\t\t\t</DeviceChain>\n")
	fmt.Fprintf(b, "\t\t\t</%s>\n", tag)
}

func midiClip(id int, t float64, notes []note, nextID int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\t\t\t\t\t\t\t\t\t<MidiClip Id=\"%d\" Time=\"%g\">\n\t\t\t\t\t\t\t\t\t\t<Name Value=\"\" />\n\t\t\t\t\t\t\t\t\t\t<Notes>\n\t\t\t\t\t\t\t\t\t\t\t<KeyTracks>\n", id, t)
	var keys []int
	seen := map[int]bool{}
	for _, n := range notes {
		if !seen[n.key] {
			seen[n.key] = true
			keys = append(keys, n.key)
		}
	}
	for i, k := range keys {
		fmt.Fprintf(&b, "\t\t\t\t\t\t\t\t\t\t\t\t<KeyTrack Id=\"%d\">\n\t\t\t\t\t\t\t\t\t\t\t\t\t<Notes>\n", i)
		for _, n := range notes {
			if n.key == k {
				fmt.Fprintf(&b, "\t\t\t\t\t\t\t\t\t\t\t\t\t\t<MidiNoteEvent Time=\"%g\" Duration=\"0.5\" Velocity=\"100\" OffVelocity=\"64\" NoteId=\"%d\" />\n", n.time, n.id)
			}
		}
		fmt.Fprintf(&b, "\t\t\t\t\t\t\t\t\t\t\t\t\t</Notes>\n\t\t\t\t\t\t\t\t\t\t\t\t\t<MidiKey Value=\"%d\" />\n\t\t\t\t\t\t\t\t\t\t\t\t</KeyTrack>\n", k)
	}
	fmt.Fprintf(&b, "\t\t\t\t\t\t\t\t\t\t\t</KeyTracks>\n\t\t\t\t\t\t\t\t\t\t\t<PerNoteEventStore>\n\t\t\t\t\t\t\t\t\t\t\t\t<EventLists />\n\t\t\t\t\t\t\t\t\t\t\t</PerNoteEventStore>\n\t\t\t\t\t\t\t\t\t\t\t<NoteIdGenerator>\n\t\t\t\t\t\t\t\t\t\t\t\t<NextId Value=\"%d\" />\n\t\t\t\t\t\t\t\t\t\t\t</NoteIdGenerator>\n\t\t\t\t\t\t\t\t\t\t</Notes>\n\t\t\t\t\t\t\t\t\t</MidiClip>\n", nextID)
	return b.String()
}

// Gzip compresses a Live Set the way Live stores it.
func Gzip(xml string) []byte {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write([]byte(xml))
	zw.Close()
	return buf.Bytes()
}

// LiveSet returns a compressed .als file.
func LiveSet(o Options) []byte { return Gzip(LiveSetXML(o)) }

// WriteAll creates the test projects used by the smoke tests:
//
//	<dir>/Song Project/Song.als                         duplicate note IDs (fixable)
//	<dir>/Song Project/Backup/Song [2026-01-05 100000].als   clean
//	<dir>/Song Project/Backup/Song [2026-01-05 110000].als   duplicate note IDs
//	<dir>/Drop Test/Song.als                            copy used for drag-and-drop tests
//	<dir>/Broken/*.als                                  one file per fault
func WriteAll(dir string) error {
	write := func(rel string, data []byte) error {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, data, 0o644)
	}
	bad := LiveSet(Options{DupNote: true})
	good := LiveSet(Options{})
	files := []struct {
		rel  string
		data []byte
	}{
		{"Song Project/Song.als", bad},
		{"Song Project/Backup/Song [2026-01-05 100000].als", good},
		{"Song Project/Backup/Song [2026-01-05 110000].als", bad},
		{"Drop Test/Song.als", bad},
		{"Broken/Healthy.als", good},
		{"Broken/Dup Track.als", LiveSet(Options{DupTrack: true})},
		{"Broken/Counter Low.als", LiveSet(Options{PointeeLow: true})},
		{"Broken/Dup Automation.als", LiveSet(Options{DupPointee: true})},
		{"Broken/Cut Off.als", bad[:len(bad)/2]},
		{"Broken/Empty.als", nil},
		{"Broken/Zeros.als", make([]byte, 4096)},
		{"Broken/Not Ableton.als", []byte("this is not a Live Set")},
	}
	for _, f := range files {
		if err := write(f.rel, f.data); err != nil {
			return err
		}
	}
	// Give the backups realistic save times.
	t1 := time.Date(2026, 1, 5, 9, 55, 0, 0, time.Local)
	t2 := time.Date(2026, 1, 5, 10, 58, 0, 0, time.Local)
	os.Chtimes(filepath.Join(dir, "Song Project/Backup/Song [2026-01-05 100000].als"), t1, t1)
	os.Chtimes(filepath.Join(dir, "Song Project/Backup/Song [2026-01-05 110000].als"), t2, t2)
	return nil
}
