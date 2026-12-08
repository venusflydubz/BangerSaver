package main

// Banger Saver - rescues Ableton Live projects that Live says are corrupt.
// It never changes the original file. Repairs are saved as "<name>_fixed.als".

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

const appVersion = "1.0"

var logo = []string{
	` ____    _    _   _  ____ _____ ____    ____    ___     _______ ____`,
	`| __ )  / \  | \ | |/ ___| ____|  _ \  / ___|  / \ \   / / ____|  _ \`,
	`|  _ \ / _ \ |  \| | |  _|  _| | |_) | \___ \ / _ \ \ / /|  _| | |_) |`,
	`| |_) / ___ \| |\  | |_| | |___|  _ <   ___) / ___ \ V / | |___|  _ <`,
	`|____/_/   \_\_| \_|\____|_____|_| \_\ |____/_/   \_\_/  |_____|_| \_\`,
}

// ---------- Output (screen + report) ----------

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
	fileLog *strings.Builder
}

func (o *out) line(color, s string) {
	if o.color && color != "" {
		fmt.Println(color + s + cReset)
	} else {
		fmt.Println(s)
	}
	if o.fileLog != nil {
		o.fileLog.WriteString(s + "\r\n")
	}
}

func (o *out) blank()         { o.line("", "") }
func (o *out) say(s string)   { o.line("", "  "+s) }
func (o *out) dim(s string)   { o.line(cGrey, "  "+s) }
func (o *out) title(s string) { o.line(cBold+cCyan, "  "+s) }
func (o *out) rule()          { o.line(cGrey, "  "+strings.Repeat("-", 74)) }
func (o *out) ok(s string)    { o.wrap(cGreen, "    [ OK  ] ", s) }
func (o *out) found(s string) { o.wrap(cYellow, "    [FOUND] ", s) }
func (o *out) fixed(s string) { o.wrap(cGreen, "    [FIXED] ", s) }
func (o *out) warn(s string)  { o.wrap(cYellow, "    [NOTE ] ", s) }
func (o *out) bad(s string)   { o.wrap(cRed, "    [ !!  ] ", s) }
func (o *out) item(s string)  { o.wrap("", "             - ", s) }
func (o *out) skip(s string)  { o.wrap(cGrey, "    [SKIP ] ", s) }
func (o *out) step(n int, s string) {
	o.blank()
	o.line(cBold, fmt.Sprintf("  STEP %d of 9 - %s", n, s))
}

// Wraps long text so it reads well in a standard console window.
func (o *out) wrap(color, prefix, s string) {
	const width = 100
	indent := strings.Repeat(" ", len(prefix))
	words := strings.Fields(s)
	cur := prefix
	first := true
	flush := func() {
		if first {
			// colour only the [TAG] part of the first line
			if o.color && color != "" {
				fmt.Println(color + prefix + cReset + cur[len(prefix):])
			} else {
				fmt.Println(cur)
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

// ---------- One file, step by step ----------

type fileResult struct {
	Path, FixedPath, ReportPath, CleanBackup string
	Status                                   string // healthy, fixed, unfixable, damaged, notals, error
}

func processFile(o *out, path string) (res fileResult) {
	res = fileResult{Path: path, Status: "error"}
	log := &strings.Builder{}
	o.fileLog = log
	defer func() { o.fileLog = nil }()

	base := filepath.Base(path)
	dir := filepath.Dir(path)
	ext := filepath.Ext(base)
	song := strings.TrimSuffix(base, ext)
	if ext == "" {
		ext = ".als"
	}

	o.blank()
	o.rule()
	o.title("Checking: " + base)
	o.dim("Folder:   " + dir)
	o.dim("Time:     " + time.Now().Format("Mon Jan 2 2006, 3:04 PM"))
	o.rule()

	var backups []BackupInfo
	var a *Analysis

	// STEP 1
	o.step(1, "Protect your original file")
	st, err := os.Stat(path)
	if err != nil {
		o.bad("Banger Saver can't open this file: " + err.Error())
		return
	}
	o.ok("Your original file is only read, never changed. Any repair is saved as a new file next to it.")

	// STEP 2
	o.step(2, "Unpack test - is the file itself damaged?")
	o.dim("Reading " + humanBytes(st.Size()) + "...")
	lr, err := loadALS(path)
	if err != nil {
		o.bad("Banger Saver can't read this file: " + err.Error())
		return
	}
	damaged := false
	if lr.Problem != "" {
		if lr.Kind == "notals" {
			o.bad(lr.Problem)
			o.blank()
			o.say("Pick the .als file inside your project folder (not a sample, preset, or zip).")
			res.Status = "notals"
			return
		}
		o.bad(lr.Problem)
		damaged = true
	} else {
		o.ok(fmt.Sprintf("Unpacked fine: %s file -> %s of project data.", humanBytes(st.Size()), humanBytes(int64(len(lr.Data)))))
		o.dim("Reading the project data...")
		a = analyze(lr.Data)
		switch {
		case a.ParseErr != nil:
			o.bad("The project data inside is cut off or scrambled: " + a.ParseErr.Error() + ".")
			damaged = true
		case a.RootTag != "Ableton":
			o.bad("This file contains data, but it isn't an Ableton Live Set.")
			res.Status = "notals"
			return
		default:
			made := a.Creator
			if made == "" {
				made = "an unknown Live version"
			}
			o.ok(fmt.Sprintf("Readable: %s lines of project data, made with %s.", commas(a.Lines), made))
		}
	}

	if damaged {
		for s := 3; s <= 6; s++ {
			o.step(s, []string{"", "", "", "Duplicate track / list IDs", "Duplicate note IDs inside MIDI clips", "Automation & modulation IDs", "Track layout"}[s])
			o.skip("Can't check - the file is damaged (see step 2).")
		}
		o.step(7, "Look through your Backup folder")
		backups = scanBackups(o, path, song)
		o.step(8, "Repair")
		o.skip("Banger Saver can't rebuild data that is missing from the file.")
		o.step(9, "Double-check the repaired file")
		o.skip("Nothing was repaired.")
		res.Status = "damaged"
		res.CleanBackup = newestClean(backups)
		resultBox(o, &res, nil, backups, dir)
		res.ReportPath = writeReport(o, dir, song, log)
		return
	}

	// STEP 3
	o.step(3, "Duplicate track / list IDs  (Live's \"Non-unique list ids\" error)")
	if len(a.ListDups) == 0 {
		o.ok(fmt.Sprintf("None. Checked %s IDs in %s lists, including all %d tracks.", commas(a.ItemsChecked), commas(a.ListsChecked), len(a.Tracks)))
	} else {
		o.found(fmt.Sprintf("%s:", plural(len(a.ListDups), "duplicate ID", "duplicate IDs")))
		for _, ld := range a.ListDups {
			o.item(fmt.Sprintf("%s: %s.", listWhere(ld), describeListGroup(ld.Items, ld.ID)))
		}
	}

	// STEP 4
	o.step(4, "Duplicate note IDs inside MIDI clips")
	if a.NoteDupClips() == 0 {
		o.ok(fmt.Sprintf("None. Checked %s notes in %s MIDI clips.", commas(a.Notes), commas(a.MidiClips)))
	} else {
		o.found(fmt.Sprintf("%s where two or more notes share one ID:", plural(a.NoteDupClips(), "MIDI clip", "MIDI clips")))
		for _, cp := range a.ClipProblems {
			for _, g := range cp.Dups {
				o.item(fmt.Sprintf("%s: %s.", clipWhere(cp.Clip), describeNoteGroup(g)))
			}
		}
	}
	if n := a.CounterOnlyClips(); n > 0 {
		o.warn(fmt.Sprintf("%s a next-note-ID counter that is behind. Harmless right now, but it can create duplicates later, so it will be corrected too.",
			plural(n, "MIDI clip has", "MIDI clips have")))
	}

	// STEP 5
	o.step(5, "Automation & modulation IDs")
	switch {
	case a.PointeeIDs == 0:
		o.ok("No automation IDs in this file (normal for older Live versions).")
	default:
		if len(a.PointeeDups) == 0 && !a.PointeeBehind() {
			o.ok(fmt.Sprintf("All %s IDs are unique, and Live's next-free ID counter is correct.", commas(a.PointeeIDs)))
		}
		if len(a.PointeeDups) > 0 {
			o.bad(fmt.Sprintf("%s used twice. Banger Saver can't fix this safely, because your automation is linked to these IDs.",
				plural(len(a.PointeeDups), "automation ID is", "automation IDs are")))
			for i, pd := range a.PointeeDups {
				if i == 10 {
					o.item(fmt.Sprintf("...and %d more.", len(a.PointeeDups)-10))
					break
				}
				o.item(fmt.Sprintf("ID %s is used by: %s", pd.ID, strings.Join(pd.Tags, ", ")))
			}
		}
		if a.PointeeBehind() {
			o.found(fmt.Sprintf("Live's next-free automation ID counter (%d) is not above the highest ID in use (%d). This will be fixed.", a.NextPointee, a.PointeeMax))
		}
	}

	// STEP 6
	o.step(6, "Track layout (scenes, clip slots, sends)")
	if len(a.Layout) == 0 {
		o.ok(fmt.Sprintf("%d tracks, %d return tracks, %d scenes - everything lines up.", len(a.Tracks), a.Returns, a.Scenes))
	} else {
		o.warn("Some things don't line up (Banger Saver only reports these, it doesn't change them):")
		for _, l := range a.Layout {
			o.item(l)
		}
	}

	fixable, unfixable := a.Fixable(), a.Unfixable()

	// STEP 7
	o.step(7, "Look through your Backup folder")
	if a.Serious() == 0 {
		o.skip("Not needed - nothing serious is wrong with this file.")
	} else {
		backups = scanBackups(o, path, song)
	}

	// STEP 8
	o.step(8, "Repair")
	var plan *RepairPlan
	var fixedData []byte
	if fixable == 0 {
		if unfixable > 0 {
			o.skip("Nothing here that Banger Saver can repair safely.")
		} else {
			o.ok("Nothing to repair.")
		}
	} else {
		plan, err = planRepairs(lr.Data, a)
		if err != nil {
			o.bad("Banger Saver couldn't plan the repair: " + err.Error())
		} else {
			fixedData = applyEdits(lr.Data, plan.Edits)
			fixedPath := uniquePath(dir, song+"_fixed", ext)
			o.dim("Writing " + filepath.Base(fixedPath) + "...")
			if err := writeALS(fixedPath, fixedData); err != nil {
				o.bad("Couldn't save the repaired file next to the original: " + err.Error())
				o.say("Try copying the whole project folder to your Desktop and running Banger Saver on that copy.")
				plan = nil
			} else {
				res.FixedPath = fixedPath
				o.fixed("Saved the repaired copy as: " + filepath.Base(fixedPath))
				for _, c := range plan.Changes {
					o.item(c)
				}
			}
		}
	}

	// STEP 9
	o.step(9, "Double-check the repaired file")
	if res.FixedPath == "" {
		o.skip("Nothing was repaired.")
	} else if verifyFixed(o, res.FixedPath, lr.Data, fixedData, plan, a) {
		res.Status = "fixed"
		for _, n := range plan.Notes {
			o.warn(n)
		}
	} else {
		os.Remove(res.FixedPath)
		o.bad("The repaired file didn't pass the double-check, so Banger Saver deleted it to keep you safe.")
		res.FixedPath = ""
	}

	switch {
	case res.Status == "fixed" && unfixable > 0:
		res.Status = "partial"
	case res.Status == "fixed":
	case a.Serious() > 0 || fixable > 0:
		res.Status = "unfixable"
	default:
		res.Status = "healthy"
	}
	res.CleanBackup = newestClean(backups)
	resultBox(o, &res, a, backups, dir)
	if res.Status != "healthy" {
		res.ReportPath = writeReport(o, dir, song, log)
	}
	return
}

func verifyFixed(o *out, fixedPath string, orig, fixed []byte, plan *RepairPlan, before *Analysis) bool {
	o.dim("Re-reading " + filepath.Base(fixedPath) + " from disk and running every check again...")
	lr, err := loadALS(fixedPath)
	if err != nil || lr.Problem != "" {
		o.bad("The saved file couldn't be read back.")
		return false
	}
	if string(lr.Data) != string(fixed) {
		o.bad("The saved file doesn't match what was written.")
		return false
	}
	if !onlyEditsDiffer(orig, lr.Data, plan.Edits) {
		o.bad("Something other than the planned repairs changed.")
		return false
	}
	a := analyze(lr.Data)
	switch {
	case a.ParseErr != nil:
		o.bad("The repaired file isn't readable: " + a.ParseErr.Error())
		return false
	case len(a.ListDups) > 0 || len(a.ClipProblems) > 0 || a.PointeeBehind():
		o.bad("Some problems are still there after the repair.")
		return false
	case len(a.Tracks) != len(before.Tracks) || a.MidiClips != before.MidiClips || a.Notes != before.Notes || a.PointeeIDs != before.PointeeIDs:
		o.bad("The track, clip or note count changed - that should never happen.")
		return false
	}
	o.ok("No ID problems left in the repaired file.")
	o.ok(fmt.Sprintf("Only %s changed out of %s. Everything else is byte-for-byte identical to your original: same %d tracks, %s MIDI clips and %s notes.",
		plural(changedLines(orig, plan.Edits), "line", "lines"), commas(before.Lines), len(a.Tracks), commas(a.MidiClips), commas(a.Notes)))
	return true
}

func scanBackups(o *out, path, song string) []BackupInfo {
	backups := listBackups(path)
	if len(backups) == 0 {
		if strings.EqualFold(filepath.Base(filepath.Dir(path)), "Backup") {
			o.skip("This file is itself a backup, so there's no separate Backup folder to check.")
		} else {
			o.warn("No backups of \"" + song + "\" found in the project's Backup folder.")
		}
		return nil
	}
	o.say(fmt.Sprintf("Found %s of \"%s\". Checking each one, oldest first...", plural(len(backups), "backup", "backups"), song))
	for i := range backups {
		checkBackup(&backups[i])
		b := backups[i]
		label := fmt.Sprintf("%-44s saved %-16s ", b.Name, when(b.Saved))
		switch b.State {
		case "clean":
			o.wrap(cGreen, "    [CLEAN] ", label)
		case "problem":
			o.wrap(cYellow, "    [ BAD ] ", label+"- "+b.Detail)
		default:
			o.wrap(cRed, "    [ !!  ] ", label+"- "+b.Detail)
		}
	}
	// When did it start?
	lastClean := -1
	for i, b := range backups {
		if b.State == "clean" {
			lastClean = i
		}
	}
	if lastClean >= 0 && lastClean < len(backups)-1 {
		o.say(fmt.Sprintf("-> The problem first shows up in the backup saved %s.", when(backups[lastClean+1].Saved)))
	}
	if lastClean >= 0 {
		b := backups[lastClean]
		o.line(cBold+cGreen, fmt.Sprintf("  -> Your newest clean backup: %s (saved %s)", bkp(b.Name), when(b.Saved)))
	} else {
		o.warn("None of the backups are clean.")
	}
	return backups
}

func newestClean(backups []BackupInfo) string {
	for i := len(backups) - 1; i >= 0; i-- {
		if backups[i].State == "clean" {
			return backups[i].Name
		}
	}
	return ""
}

func resultBox(o *out, res *fileResult, a *Analysis, backups []BackupInfo, dir string) {
	o.blank()
	o.rule()
	fallback := func(n int) int {
		// A newer backup that only has fixable problems loses less work than the newest clean one.
		if len(backups) > 0 {
			nb := backups[len(backups)-1]
			if nb.State == "problem" && nb.Fixable {
				o.say(fmt.Sprintf("%d. Least work lost: run Banger Saver on your newest backup, which has a problem it CAN fix:", n))
				o.say("      " + bkp(nb.Name) + "  (saved " + when(nb.Saved) + ")")
				n++
			}
		}
		if res.CleanBackup != "" {
			o.say(fmt.Sprintf("%d. Or open your newest clean backup:  %s", n, bkp(res.CleanBackup)))
			o.say("   It's missing whatever you did after that save, but it should open as-is.")
		} else {
			o.say(fmt.Sprintf("%d. Try the newest file in the project's Backup folder.", n))
		}
		return n + 1
	}
	switch res.Status {
	case "fixed", "partial":
		if res.Status == "fixed" {
			o.line(cBold+cGreen, "  RESULT: FIXED - your banger is saved")
		} else {
			o.line(cBold+cYellow, "  RESULT: PARTLY FIXED")
			o.say("Some problems were repaired, but the duplicate automation IDs in step 5 are still there.")
		}
		o.blank()
		o.title("WHAT TO DO NOW")
		o.say("1. Open this file in Ableton (it's in the same folder as your original, so all samples are found):")
		o.line(cBold, "      "+filepath.Base(res.FixedPath))
		o.say("2. If it opens: save it, then bounce stems and back up the project, just in case.")
		o.say("   Once you're happy, you can rename it back to your normal name.")
		o.say("3. If Ableton still says it's corrupt:")
		if res.CleanBackup != "" {
			o.say("   open your newest clean backup instead:  " + bkp(res.CleanBackup))
		} else {
			o.say("   try the newest file in the project's Backup folder.")
		}
		o.say("   You can also send the Banger Saver report and the original file to Ableton Support.")
	case "healthy":
		o.line(cBold+cGreen, "  RESULT: NO PROBLEMS FOUND")
		o.blank()
		o.say("Banger Saver didn't find any of the problems it knows how to fix. Nothing was changed.")
		o.say("If Ableton still won't open this file:")
		bs := listBackups(res.Path)
		if len(bs) > 0 {
			o.say("1. Try the newest backup:  " + bkp(bs[len(bs)-1].Name))
		} else {
			o.say("1. Try the newest file in the project's Backup folder.")
		}
		o.say("2. Send the exact error message and the file to Ableton Support.")
	case "damaged":
		o.line(cBold+cRed, "  RESULT: THE FILE ITSELF IS DAMAGED")
		o.blank()
		o.say("Part of the file is missing or scrambled, so there's nothing for Banger Saver to repair.")
		n := fallback(1)
		o.say(fmt.Sprintf("%d. Send the original file to Ableton Support - they can sometimes recover more.", n))
	default: // unfixable
		o.line(cBold+cYellow, "  RESULT: CAN'T BE REPAIRED AUTOMATICALLY")
		o.blank()
		o.say("Banger Saver found a problem (see above) that it can't fix safely. Your original is untouched.")
		n := fallback(1)
		o.say(fmt.Sprintf("%d. Send the original file and the Banger Saver report to Ableton Support.", n))
	}
	o.rule()
}

func writeReport(o *out, dir, song string, log *strings.Builder) string {
	p := filepath.Join(dir, "Banger Saver report - "+song+".txt")
	header := "BANGER SAVER v" + appVersion + " report\r\n" +
		"Bar numbers assume 4/4. Banger Saver never changes your original .als file.\r\n\r\n"
	if err := os.WriteFile(p, []byte(header+log.String()), 0o644); err != nil {
		o.dim("(Couldn't save the report file: " + err.Error() + ")")
		return ""
	}
	o.dim("A copy of everything above was saved as: " + filepath.Base(p))
	return p
}

// bkp gives a backup's path relative to the project folder, e.g. Backup\Song [..].als
func bkp(name string) string { return filepath.Join("Backup", name) }

func joinAnd(xs []string) string {
	switch len(xs) {
	case 0:
		return ""
	case 1:
		return xs[0]
	case 2:
		return xs[0] + " and " + xs[1]
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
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

func expandInputs(o *out, paths []string) []string {
	var files []string
	for _, p := range paths {
		p = strings.TrimSpace(strings.Trim(p, `"`))
		if p == "" {
			continue
		}
		st, err := os.Stat(p)
		if err != nil {
			o.bad("Can't find: " + p)
			continue
		}
		if !st.IsDir() {
			files = append(files, p)
			continue
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			o.bad("Can't open folder: " + p)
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
			o.warn("No .als files directly inside the folder \"" + filepath.Base(p) + "\". Pick the project folder itself (the one with your .als file in it).")
		} else {
			o.say(fmt.Sprintf("Project folder \"%s\": found %s.", filepath.Base(p), plural(n, ".als file", ".als files")))
		}
	}
	return files
}

// ---------- Main ----------

func main() {
	runtime.LockOSThread()
	o := &out{color: setupConsole()}
	pause := true
	var args []string
	for _, a := range os.Args[1:] {
		if a == "--no-pause" {
			pause = false
			continue
		}
		args = append(args, a)
	}

	defer func() {
		if r := recover(); r != nil {
			o.blank()
			o.bad(fmt.Sprintf("Something unexpected went wrong: %v", r))
			o.dim(strings.ReplaceAll(string(debug.Stack()), "\n", " | "))
			o.say("Your original files were not changed.")
			if pause {
				o.blank()
				o.say("Press Enter to close Banger Saver.")
				readLine()
			}
		}
	}()

	o.banner()
	paths := args
	if len(paths) == 0 {
		o.howTo()
		o.blank()
		o.say("Opening the file picker...")
		picked, err := pickFiles()
		if err != nil {
			o.dim("(The file picker couldn't open: " + err.Error() + ")")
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

	files := expandInputs(o, paths)
	var results []fileResult
	for _, f := range files {
		results = append(results, processFile(o, f))
	}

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
