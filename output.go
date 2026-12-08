package main

// Everything Banger Saver says goes through "out": it prints to the console
// (CLI mode), keeps a copy for the report file, and sends live events to the
// app window (Windows GUI in-process, Mac app via --json).

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

// Event is one thing that happened while checking.
type Event struct {
	Ev     string      `json:"ev"`              // file, step, line, result, done, none
	N      int         `json:"n,omitempty"`     // step number 1-9
	Title  string      `json:"title,omitempty"` // step title
	Kind   string      `json:"kind,omitempty"`  // ok found fixed note bad item skip say dim clean oldbad olddamaged
	Text   string      `json:"text,omitempty"`
	Path   string      `json:"path,omitempty"`
	Index  int         `json:"index,omitempty"`
	Count  int         `json:"count,omitempty"`
	Result *fileResult `json:"result,omitempty"`
}

const (
	cReset  = "\x1b[0m"
	cBold   = "\x1b[1m"
	cGreen  = "\x1b[92m"
	cYellow = "\x1b[93m"
	cRed    = "\x1b[91m"
	cCyan   = "\x1b[96m"
	cMag    = "\x1b[95m"
	cGrey   = "\x1b[90m"
)

type out struct {
	color   bool
	quiet   bool        // don't print (app window and --json modes)
	sink    func(Event) // live events for the app window
	fileLog *strings.Builder
	curStep int
}

func (o *out) emit(e Event) {
	if o.sink != nil {
		o.sink(e)
	}
}

func (o *out) print(s string) {
	if !o.quiet {
		fmt.Println(s)
	}
}

func (o *out) line(color, s string) {
	if o.color && color != "" {
		o.print(color + s + cReset)
	} else {
		o.print(s)
	}
	if o.fileLog != nil {
		o.fileLog.WriteString(s + "\r\n")
	}
}

func (o *out) blank()         { o.line("", "") }
func (o *out) title(s string) { o.line(cBold+cCyan, "  "+s) }
func (o *out) rule()          { o.line(cGrey, "  "+strings.Repeat("-", 74)) }
func (o *out) tell(s string)  { o.line("", "  "+s) } // console/report only
func (o *out) say(s string) {
	o.line("", "  "+s)
	o.emit(Event{Ev: "line", N: o.curStep, Kind: "say", Text: s})
}
func (o *out) dim(s string) {
	o.line(cGrey, "  "+s)
	o.emit(Event{Ev: "line", N: o.curStep, Kind: "dim", Text: s})
}
func (o *out) ok(s string)    { o.wrap(cGreen, "    [ OK  ] ", s, "ok") }
func (o *out) found(s string) { o.wrap(cYellow, "    [FOUND] ", s, "found") }
func (o *out) fixed(s string) { o.wrap(cGreen, "    [FIXED] ", s, "fixed") }
func (o *out) warn(s string)  { o.wrap(cYellow, "    [NOTE ] ", s, "note") }
func (o *out) bad(s string)   { o.wrap(cRed, "    [ !!  ] ", s, "bad") }
func (o *out) item(s string)  { o.wrap("", "             - ", s, "item") }
func (o *out) skip(s string)  { o.wrap(cGrey, "    [SKIP ] ", s, "skip") }
func (o *out) step(n int, s string) {
	o.curStep = n
	o.blank()
	o.line(cBold, fmt.Sprintf("  STEP %d of 9 - %s", n, s))
	o.emit(Event{Ev: "step", N: n, Title: s})
}

// wrap prints a tagged line, wrapped so it reads well in a console window.
func (o *out) wrap(color, prefix, s, kind string) {
	o.emit(Event{Ev: "line", N: o.curStep, Kind: kind, Text: s})
	const width = 100
	indent := strings.Repeat(" ", len(prefix))
	words := strings.Fields(s)
	cur := prefix
	first := true
	flush := func() {
		if first {
			if o.color && color != "" {
				o.print(color + prefix + cReset + cur[len(prefix):])
			} else {
				o.print(cur)
			}
			if o.fileLog != nil {
				o.fileLog.WriteString(cur + "\r\n")
			}
			first = false
		} else {
			o.line("", cur)
		}
	}
	for _, w := range words {
		if len(cur)+len(w)+1 > width && strings.TrimSpace(cur) != strings.TrimSpace(prefix) && cur != indent {
			flush()
			cur = indent
		}
		if cur == prefix || cur == indent {
			cur += w
		} else {
			cur += " " + w
		}
	}
	flush()
}

// jsonSink writes one JSON object per line to stdout (used by the Mac app).
func jsonSink() func(Event) {
	var mu sync.Mutex
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	return func(e Event) {
		mu.Lock()
		defer mu.Unlock()
		enc.Encode(e)
	}
}
