package main

// Banger Saver - rescues Ableton Live projects that Live says are corrupt.
// It never changes the original file. Repairs are saved as "<name>_fixed.als".
//
//   Banger Saver.exe / Banger Saver.app   the app window (drop a file, see the result)
//   --cli [files]                         console mode (the original step-by-step text)
//   --no-pause [files]                    console mode without "Press Enter" (tests)
//   --json [files]                        live events as JSON lines (used by the Mac app)
//   --activate KEY / --license / --deactivate   serial key tools (print JSON)

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

const appVersion = "1.2"

var logo = []string{
	` ____    _    _   _  ____ _____ ____    ____    ___     _______ ____`,
	`| __ )  / \  | \ | |/ ___| ____|  _ \  / ___|  / \ \   / / ____|  _ \`,
	`|  _ \ / _ \ |  \| | |  _|  _| | |_) | \___ \ / _ \ \ / /|  _| | |_) |`,
	`| |_) / ___ \| |\  | |_| | |___|  _ <   ___) / ___ \ V / | |___|  _ <`,
	`|____/_/   \_\_| \_|\____|_____|_| \_\ |____/_/   \_\_/  |_____|_| \_\`,
}

// ---------- Console mode ----------

func (o *out) banner() {
	o.blank()
	for _, l := range logo {
		o.line(cBold+cMag, "  "+l)
	}
	o.blank()
	o.line(cBold, fmt.Sprintf("  v%s  -  Rescues Ableton Live projects that say \"The document ... is corrupt\"", appVersion))
	o.dim("Your original file is never changed. Repairs are saved as a new \"_fixed\" copy.")
}

func (o *out) howTo() {
	o.blank()
	o.title("HOW TO USE")
	o.say("1. In the window that opens, pick the .als file that Ableton says is corrupt.")
	o.say("   It's inside your project folder, for example:  " + filepath.Join("VIBRATE Project", "VIBRATE.als"))
	o.say("2. Wait while Banger Saver checks it, step by step. Big projects take up to a minute.")
	o.say("3. If it can fix it, it saves a NEW file next to the original called  <name>_fixed.als")
	o.say("4. Open that _fixed file in Ableton.")
	o.blank()
	o.dim("Shortcut: you can also drag an .als file (or a whole project folder) onto " + dropTarget + ".")
}

// ---------- Input ----------

var stdin = bufio.NewReader(os.Stdin)

func readLine() (string, bool) {
	s, err := stdin.ReadString('\n')
	if err != nil && s == "" {
		return "", false
	}
	return strings.TrimRight(s, "\r\n"), true
}

// Paths dragged into a console window arrive quoted when they contain spaces.
func parseTypedPaths(line string) []string {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	if un := strings.Trim(line, `"'`); fileExists(un) {
		return []string{un}
	}
	if os.PathSeparator == '/' {
		return splitShellWords(line)
	}
	var out []string
	for len(line) > 0 {
		line = strings.TrimLeft(line, " \t")
		if line == "" {
			break
		}
		if line[0] == '"' {
			end := strings.IndexByte(line[1:], '"')
			if end < 0 {
				out = append(out, line[1:])
				break
			}
			out = append(out, line[1:1+end])
			line = line[2+end:]
			continue
		}
		end := strings.IndexAny(line, " \t")
		if end < 0 {
			out = append(out, line)
			break
		}
		out = append(out, line[:end])
		line = line[end:]
	}
	return out
}

// On Mac, dragging a file into Terminal types its path with backslash-escaped
// spaces (/Users/me/VIBRATE\ Project/VIBRATE.als), sometimes in quotes.
func splitShellWords(line string) []string {
	var out []string
	var cur strings.Builder
	inWord := false
	var quote rune
	runes := []rune(line)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case quote == 0 && (c == '"' || c == '\''):
			quote, inWord = c, true
		case c == '\\' && quote != '\'' && i+1 < len(runes):
			i++
			cur.WriteRune(runes[i])
			inWord = true
		case quote == 0 && (c == ' ' || c == '\t'):
			if inWord {
				out = append(out, cur.String())
				cur.Reset()
				inWord = false
			}
		default:
			cur.WriteRune(c)
			inWord = true
		}
	}
	if inWord {
		out = append(out, cur.String())
	}
	return out
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// expandInputs turns dropped files and project folders into a list of .als
// files. The second result explains why, when nothing usable was found.
func expandInputs(o *out, paths []string) ([]string, string) {
	var files []string
	why := ""
	for _, p := range paths {
		p = strings.TrimSpace(strings.Trim(p, `"`))
		if p == "" {
			continue
		}
		st, err := os.Stat(p)
		if err != nil {
			o.bad("Can't find: " + p)
			why = "Banger Saver can't find " + filepath.Base(p) + "."
			continue
		}
		if !st.IsDir() {
			files = append(files, p)
			continue
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			o.bad("Can't open folder: " + p)
			why = "Banger Saver can't open the folder " + filepath.Base(p) + "."
			continue
		}
		n := 0
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".als") && !strings.HasPrefix(e.Name(), "._") {
				files = append(files, filepath.Join(p, e.Name()))
				n++
			}
		}
		if n == 0 {
			why = "There are no .als files directly inside \"" + filepath.Base(p) + "\". Pick your project folder itself (the one with your .als file in it), or the .als file."
			o.warn(why)
		} else {
			o.say(fmt.Sprintf("Project folder \"%s\": found %s.", filepath.Base(p), plural(n, ".als file", ".als files")))
		}
	}
	return files, why
}

// ---------- Main ----------

type flags struct {
	cli, noPause, json, license, deactivate bool
	activate                                string
}

func parseArgs(args []string) ([]string, flags) {
	var f flags
	var paths []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--cli":
			f.cli = true
		case "--no-pause":
			f.noPause = true
		case "--json":
			f.json = true
		case "--license":
			f.license = true
		case "--deactivate":
			f.deactivate = true
		case "--activate":
			if i+1 < len(args) {
				i++
				f.activate = args[i]
			} else {
				f.activate = " " // empty key: reported as badly formatted
			}
		default:
			if strings.HasPrefix(a, "-psn_") { // old macOS launch argument
				continue
			}
			paths = append(paths, a)
		}
	}
	return paths, f
}

func main() {
	runtime.LockOSThread()
	paths, f := parseArgs(os.Args[1:])
	switch {
	case f.activate != "":
		activateMain(f.activate)
	case f.license:
		licenseMain()
	case f.deactivate:
		deactivateMain()
	case f.json:
		jsonMain(paths)
	case hasGUI && !f.cli && !f.noPause:
		guiMain(paths)
	default:
		cliMain(paths, !f.noPause)
	}
}

// runAll checks every file, sending live events to o.
func runAll(o *out, paths []string) []fileResult {
	files, why := expandInputs(o, paths)
	if len(files) == 0 {
		if why == "" {
			why = "Nothing to check."
		}
		o.emit(Event{Ev: "none", Text: why})
	}
	var results []fileResult
	for i, f := range files {
		o.emit(Event{Ev: "file", Path: f, Index: i + 1, Count: len(files)})
		r := safeProcess(o, f)
		o.emit(Event{Ev: "result", Result: &r, Index: i + 1, Count: len(files)})
		results = append(results, r)
	}
	o.emit(Event{Ev: "done", Count: len(files)})
	return results
}

// safeProcess never lets one bad file crash the whole app.
func safeProcess(o *out, path string) (r fileResult) {
	defer func() {
		if p := recover(); p != nil {
			r = fileResult{Path: path, Name: filepath.Base(path), Folder: filepath.Dir(path), Status: "error",
				Headline: "Something went wrong.",
				Summary:  fmt.Sprintf("Banger Saver hit an unexpected problem (%v). Your original file was not changed.", p)}
			o.fileLog = nil
		}
	}()
	return processFile(o, path)
}

func jsonMain(paths []string) {
	o := &out{quiet: true, sink: jsonSink()}
	if _, ok := currentLicense(); !ok {
		o.emit(Event{Ev: "locked", Text: lockedMessage})
		o.emit(Event{Ev: "done"})
		os.Exit(3)
	}
	runAll(o, paths)
}

func cliMain(args []string, pause bool) {
	attachConsole()
	o := &out{color: setupConsole()}

	defer func() {
		if r := recover(); r != nil {
			o.blank()
			o.bad(fmt.Sprintf("Something unexpected went wrong: %v", r))
			o.line(cGrey, "  "+strings.ReplaceAll(string(debug.Stack()), "\n", " | "))
			o.say("Your original files were not changed.")
			if pause {
				o.blank()
				o.say("Press Enter to close Banger Saver.")
				readLine()
			}
		}
	}()

	o.banner()
	if !cliLicense(o, pause) {
		return
	}
	paths := args
	if len(paths) == 0 {
		o.howTo()
		o.blank()
		o.say("Opening the file picker...")
		picked, err := pickFiles(0)
		if err != nil {
			o.line(cGrey, "  (The file picker couldn't open: "+err.Error()+")")
		}
		if len(picked) == 0 {
			o.blank()
			o.say("No file picked. You can also drag your .als file (or the whole project folder)")
			o.say("into THIS window and press Enter. Or just press Enter to quit.")
			fmt.Print("  > ")
			line, _ := readLine()
			picked = parseTypedPaths(line)
			if len(picked) == 0 {
				o.say("Nothing to check. Bye!")
				if pause {
					time.Sleep(1500 * time.Millisecond)
				}
				return
			}
		}
		paths = picked
	}

	results := runAll(o, paths)

	if len(results) > 1 {
		o.blank()
		o.title("SUMMARY")
		for _, r := range results {
			label := map[string]string{
				"fixed": "FIXED -> " + filepath.Base(r.FixedPath), "partial": "PARTLY FIXED -> " + filepath.Base(r.FixedPath),
				"healthy": "no problems found", "damaged": "file is damaged - use a backup",
				"unfixable": "can't be repaired automatically", "notals": "not an Ableton Live Set", "error": "couldn't be read",
			}[r.Status]
			o.say(fmt.Sprintf("%-40s %s", filepath.Base(r.Path), label))
		}
	}

	reveal := ""
	for _, r := range results {
		if r.FixedPath != "" {
			reveal = r.FixedPath
			break
		}
	}
	if !pause {
		return
	}
	o.blank()
	if reveal != "" && canReveal {
		o.line(cBold, "  Press Enter to open the folder with your fixed file (or just close this window).")
		if _, ok := readLine(); ok {
			revealFile(reveal)
		}
	} else {
		o.line(cBold, "  Press Enter to close Banger Saver.")
		readLine()
	}
}

// cliLicense makes sure console mode is activated, asking for a key if needed.
func cliLicense(o *out, interactive bool) bool {
	if body, ok := currentLicense(); ok {
		o.line(cGrey, "  Activated: "+maskedKey(body))
		return true
	}
	o.blank()
	o.say("Banger Saver isn't activated yet.")
	if !interactive {
		o.say("Activate it first: open Banger Saver, or run  banger-saver --activate BSVR-XXXX-XXXX-XXXX-XXXX")
		os.Exit(3)
	}
	for tries := 0; tries < 3; tries++ {
		o.say("Paste the serial key from your purchase email and press Enter:")
		fmt.Print("  > ")
		line, ok := readLine()
		if !ok || strings.TrimSpace(line) == "" {
			return false
		}
		body, err := activateKey(line)
		if err == nil {
			o.ok("Activated - thanks for buying Banger Saver! (" + maskedKey(body) + ")")
			return true
		}
		o.bad(err.Error())
	}
	return false
}
