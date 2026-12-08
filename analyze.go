package main

// The checks Banger Saver runs on a Live Set — the same ones done by hand
// when VIBRATE.als was repaired:
//   * duplicate IDs inside any list (tracks, clips, scenes...)  -> "Non-unique list ids"
//   * duplicate note IDs inside a MIDI clip (and the clip's next-note-ID counter)
//   * automation / modulation IDs: duplicates, and Live's NextPointeeId counter
//   * track layout: clip slots vs scenes, sends vs return tracks

import (
	"bytes"
	"html"
	"sort"
	"strconv"
	"strings"
)

type listItem struct {
	Tag, ID, Name string
	Start, End    int
}

type TrackInfo struct {
	Tag, ID, Name string
	ClipSlots     int // -1 = unknown
	Sends         int // -1 = unknown
}

type NoteRef struct {
	ID         string
	Num        int
	Start, End int
	Key        int // MIDI key, -1 unknown
	Time       string
}

type ClipInfo struct {
	ID, Name, Time     string
	Arrangement        bool
	Track              *TrackInfo
	Notes              []NoteRef
	HasNext            bool
	NextVal            int
	NextStart, NextEnd int
	badIDs             bool
	ktFirst            int
	ktKey              int
}

type DupGroup struct {
	ID    string
	Notes []NoteRef
}

type ClipProblem struct {
	Clip          *ClipInfo
	Dups          []DupGroup
	MaxID         int
	CounterBehind bool
}

type ListDup struct {
	ParentTag   string
	ParentStart int
	Context     string // name of the track the list sits in, if any
	ID          string
	Items       []listItem
	ListIDs     []string
}

type PointeeDup struct {
	ID   string
	Tags []string
}

type Analysis struct {
	ParseErr       error
	RootTag        string
	Creator        string
	Lines          int
	Tracks         []*TrackInfo
	Scenes         int
	ScenesSeen     bool
	Returns        int
	ListsChecked   int
	ItemsChecked   int
	ListDups       []ListDup
	MidiClips      int
	Notes          int
	ClipProblems   []ClipProblem
	PointeeIDs     int
	PointeeMax     int
	PointeeDups    []PointeeDup
	HasNextPointee bool
	NextPointee    int
	NextPStart     int
	NextPEnd       int
	Layout         []string
}

func (a *Analysis) NoteDupClips() int {
	n := 0
	for _, cp := range a.ClipProblems {
		if len(cp.Dups) > 0 {
			n++
		}
	}
	return n
}

func (a *Analysis) CounterOnlyClips() int {
	n := 0
	for _, cp := range a.ClipProblems {
		if len(cp.Dups) == 0 && cp.CounterBehind {
			n++
		}
	}
	return n
}

func (a *Analysis) PointeeBehind() bool {
	return a.HasNextPointee && a.PointeeIDs > 0 && a.NextPointee <= a.PointeeMax
}

// Serious problems that can stop Live from opening the file.
func (a *Analysis) Serious() int {
	n := len(a.ListDups) + a.NoteDupClips() + len(a.PointeeDups)
	if a.PointeeBehind() {
		n++
	}
	return n
}

// Problems Banger Saver repairs automatically.
func (a *Analysis) Fixable() int {
	n := len(a.ListDups) + len(a.ClipProblems)
	if a.PointeeBehind() {
		n++
	}
	return n
}

func (a *Analysis) Unfixable() int { return len(a.PointeeDups) }

var pointeeExact = map[string]bool{"AutomationTarget": true, "ModulationTarget": true, "Pointee": true}

// Elements whose IDs share Live's global "pointee" numbering (automation targets).
func isPointeeTag(t string) bool {
	return pointeeExact[t] || strings.HasSuffix(t, "ModulationTarget") || strings.HasPrefix(t, "ControllerTargets.")
}

type frame struct {
	tag        string
	start, end int
	id         string
	hasID      bool
	name       string
	items      []listItem
	nChild     int
	track      *TrackInfo
	clip       *ClipInfo
}

type analyzer struct {
	a        *Analysis
	stack    []frame
	curTrack *TrackInfo
	curClip  *ClipInfo
	pointee  map[string][]string
}

func analyze(data []byte) *Analysis {
	an := &analyzer{a: &Analysis{}, pointee: make(map[string][]string, 1<<14)}
	an.a.Lines = bytes.Count(data, []byte{'\n'}) + 1
	an.a.ParseErr = scanXML(data, an.onStart, an.onEnd)
	an.finish()
	return an.a
}

func unesc(b []byte) string {
	if bytes.IndexByte(b, '&') < 0 {
		return string(b)
	}
	return html.UnescapeString(string(b))
}

func (an *analyzer) onStart(t *tagInfo) {
	tag := string(t.name)
	f := frame{tag: tag, start: t.start, end: t.end}
	var val, noteID, timeV, creator []byte
	var hasVal, hasNote bool
	for _, at := range t.attrs {
		switch string(at.name) {
		case "Id":
			f.id, f.hasID = string(at.val), true
		case "Value":
			val, hasVal = at.val, true
		case "NoteId":
			noteID, hasNote = at.val, true
		case "Time":
			timeV = at.val
		case "Creator":
			creator = at.val
		}
	}
	depth := len(an.stack)
	var parent *frame
	if depth > 0 {
		parent = &an.stack[depth-1]
		parent.nChild++
	}

	switch {
	case depth == 0:
		an.a.RootTag = tag
		an.a.Creator = unesc(creator)
	case depth == 3 && parent.tag == "Tracks" && an.stack[1].tag == "LiveSet":
		f.track = &TrackInfo{Tag: tag, ID: f.id, ClipSlots: -1, Sends: -1}
		an.curTrack = f.track
	case depth == 2 && parent.tag == "LiveSet" && tag == "NextPointeeId" && hasVal:
		if v, err := strconv.Atoi(string(val)); err == nil {
			an.a.HasNextPointee, an.a.NextPointee = true, v
			an.a.NextPStart, an.a.NextPEnd = t.start, t.end
		}
	}

	// Names: clips etc. use <Name Value="..."/>, tracks use <Name><EffectiveName Value="..."/>.
	if tag == "Name" && hasVal && parent != nil && parent.name == "" {
		parent.name = unesc(val)
	}
	if tag == "EffectiveName" && hasVal && depth >= 2 && parent.tag == "Name" {
		gp := &an.stack[depth-2]
		if gp.name == "" {
			gp.name = unesc(val)
			if gp.track != nil {
				gp.track.Name = gp.name
			}
		}
	}

	if isPointeeTag(tag) && f.hasID {
		an.pointee[f.id] = append(an.pointee[f.id], tag)
		if v, err := strconv.Atoi(f.id); err == nil && v > an.a.PointeeMax {
			an.a.PointeeMax = v
		}
	}

	if tag == "MidiClip" {
		c := &ClipInfo{ID: f.id, Time: string(timeV), Track: an.curTrack, ktKey: -1}
		if depth >= 2 && parent.tag == "Events" && an.stack[depth-2].tag == "ArrangerAutomation" {
			c.Arrangement = true
		}
		f.clip = c
		an.curClip = c
	} else if c := an.curClip; c != nil {
		switch {
		case tag == "MidiNoteEvent" && hasNote:
			v, err := strconv.Atoi(string(noteID))
			if err != nil {
				c.badIDs = true
			}
			c.Notes = append(c.Notes, NoteRef{ID: string(noteID), Num: v, Start: t.start, End: t.end, Key: c.ktKey, Time: string(timeV)})
			an.a.Notes++
		case tag == "KeyTrack":
			c.ktFirst, c.ktKey = len(c.Notes), -1
		case tag == "MidiKey" && hasVal && parent.tag == "KeyTrack":
			if k, err := strconv.Atoi(string(val)); err == nil {
				c.ktKey = k
				for i := c.ktFirst; i < len(c.Notes); i++ {
					c.Notes[i].Key = k
				}
			}
		case tag == "NextId" && hasVal && parent.tag == "NoteIdGenerator":
			if v, err := strconv.Atoi(string(val)); err == nil {
				c.HasNext, c.NextVal, c.NextStart, c.NextEnd = true, v, t.start, t.end
			}
		}
	}

	an.stack = append(an.stack, f)
}

func (an *analyzer) onEnd(_ []byte) {
	n := len(an.stack)
	f := an.stack[n-1]
	an.stack = an.stack[:n-1]
	if n >= 2 && f.hasID && !isPointeeTag(f.tag) {
		p := &an.stack[n-2]
		p.items = append(p.items, listItem{Tag: f.tag, ID: f.id, Name: f.name, Start: f.start, End: f.end})
	}
	if len(f.items) > 0 {
		an.a.ListsChecked++
		an.a.ItemsChecked += len(f.items)
		if len(f.items) > 1 {
			an.checkList(&f)
		}
	}
	st := an.stack
	switch {
	case f.track != nil:
		if f.track.Name == "" {
			f.track.Name = f.name
		}
		an.a.Tracks = append(an.a.Tracks, f.track)
		if f.track.Tag == "ReturnTrack" {
			an.a.Returns++
		}
		an.curTrack = nil
	case f.clip != nil:
		f.clip.Name = f.name
		an.checkClip(f.clip)
		an.curClip = nil
		an.a.MidiClips++
	case f.tag == "ClipSlotList" && an.curTrack != nil && an.curTrack.ClipSlots < 0:
		an.curTrack.ClipSlots = f.nChild
	case f.tag == "Sends" && len(st) >= 3 && st[len(st)-1].tag == "Mixer" && st[len(st)-2].tag == "DeviceChain" && st[len(st)-3].track != nil:
		st[len(st)-3].track.Sends = f.nChild
	case f.tag == "Scenes" && len(st) == 2 && st[1].tag == "LiveSet":
		an.a.Scenes, an.a.ScenesSeen = f.nChild, true
	}
}

func (an *analyzer) checkList(f *frame) {
	items := f.items
	dup := false
	if len(items) <= 16 {
		for i := 0; i < len(items) && !dup; i++ {
			for j := i + 1; j < len(items); j++ {
				if items[i].ID == items[j].ID {
					dup = true
					break
				}
			}
		}
	} else {
		seen := make(map[string]struct{}, len(items))
		for _, it := range items {
			if _, ok := seen[it.ID]; ok {
				dup = true
				break
			}
			seen[it.ID] = struct{}{}
		}
	}
	if !dup {
		return
	}
	groups := map[string][]listItem{}
	var order []string
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.ID
		if _, ok := groups[it.ID]; !ok {
			order = append(order, it.ID)
		}
		groups[it.ID] = append(groups[it.ID], it)
	}
	ctx := ""
	if an.curTrack != nil {
		ctx = an.curTrack.Name
	}
	for _, id := range order {
		if g := groups[id]; len(g) > 1 {
			an.a.ListDups = append(an.a.ListDups, ListDup{
				ParentTag: f.tag, ParentStart: f.start, Context: ctx, ID: id, Items: g, ListIDs: ids,
			})
		}
	}
}

func (an *analyzer) checkClip(c *ClipInfo) {
	if len(c.Notes) == 0 || c.badIDs {
		c.Notes = nil
		return
	}
	count := make(map[string]int, len(c.Notes))
	var order []string
	maxID := -1
	for _, nr := range c.Notes {
		if nr.Num > maxID {
			maxID = nr.Num
		}
		if count[nr.ID] == 0 {
			order = append(order, nr.ID)
		}
		count[nr.ID]++
	}
	var dups []DupGroup
	for _, id := range order {
		if count[id] > 1 {
			g := DupGroup{ID: id}
			for _, nr := range c.Notes {
				if nr.ID == id {
					g.Notes = append(g.Notes, nr)
				}
			}
			dups = append(dups, g)
		}
	}
	behind := c.HasNext && c.NextVal <= maxID
	if len(dups) > 0 || behind {
		an.a.ClipProblems = append(an.a.ClipProblems, ClipProblem{Clip: c, Dups: dups, MaxID: maxID, CounterBehind: behind})
	}
	c.Notes = nil // keep only what the repair needs (in Dups)
}

func (an *analyzer) finish() {
	a := an.a
	a.PointeeIDs = len(an.pointee)
	for id, tags := range an.pointee {
		if len(tags) > 1 {
			a.PointeeDups = append(a.PointeeDups, PointeeDup{ID: id, Tags: tags})
		}
	}
	sort.Slice(a.PointeeDups, func(i, j int) bool {
		x, _ := strconv.Atoi(a.PointeeDups[i].ID)
		y, _ := strconv.Atoi(a.PointeeDups[j].ID)
		return x < y
	})
	for _, t := range a.Tracks {
		name := t.Name
		if name == "" {
			name = "(unnamed)"
		}
		if t.Tag != "ReturnTrack" && t.ClipSlots >= 0 && a.ScenesSeen && t.ClipSlots != a.Scenes {
			a.Layout = append(a.Layout, "Track \""+name+"\" has "+strconv.Itoa(t.ClipSlots)+" clip slots but the set has "+strconv.Itoa(a.Scenes)+" scenes.")
		}
		if t.Sends >= 0 && t.Sends != a.Returns {
			a.Layout = append(a.Layout, "Track \""+name+"\" has "+strconv.Itoa(t.Sends)+" sends but the set has "+strconv.Itoa(a.Returns)+" return tracks.")
		}
	}
}
