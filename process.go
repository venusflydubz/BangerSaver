package main

// processFile runs the 9 steps on one .als file - the same steps used to
// hand-repair VIBRATE.als - and returns a plain-English result.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Short step names used by the app windows.
var stepNames = [10]string{"",
	"Protect your original",
	"Unpack test",
	"Duplicate track & list IDs",
	"Duplicate note IDs",
	"Automation IDs",
	"Track layout",
	"Backup folder",
	"Repair",
	"Double-check",
}

type fileResult struct {
	Path               string   `json:"path"`
	Name               string   `json:"name"`
	Folder             string   `json:"folder"`
	Status             string   `json:"status"` // fixed partial healthy damaged unfixable notals error
	Headline           string   `json:"headline"`
	Summary            string   `json:"summary"`
	FixedPath          string   `json:"fixedPath,omitempty"`
	ReportPath         string   `json:"reportPath,omitempty"`
	LinesChanged       int      `json:"linesChanged,omitempty"`
	Found              []string `json:"found,omitempty"`
	Changes            []string `json:"changes,omitempty"`
	Notes              []string `json:"notes,omitempty"`
	CleanBackup        string   `json:"cleanBackup,omitempty"` // file name
	CleanBackupPath    string   `json:"cleanBackupPath,omitempty"`
	CleanBackupSaved   string   `json:"cleanBackupSaved,omitempty"`
	FixableBackup      string   `json:"fixableBackup,omitempty"`
	FixableBackupPath  string   `json:"fixableBackupPath,omitempty"`
	FixableBackupSaved string   `json:"fixableBackupSaved,omitempty"`
	NewestBackup       string   `json:"newestBackup,omitempty"`
	NewestBackupPath   string   `json:"newestBackupPath,omitempty"`
}

func processFile(o *out, path string) (res fileResult) {
	base := filepath.Base(path)
	dir := filepath.Dir(path)
	ext := filepath.Ext(base)
	song := strings.TrimSuffix(base, ext)
	if ext == "" {
		ext = ".als"
	}
	res = fileResult{Path: path, Name: base, Folder: dir, Status: "error"}
	log := &strings.Builder{}
	o.fileLog = log
	o.curStep = 0
	defer func() { o.fileLog = nil }()

	o.blank()
	o.rule()
	o.title("Checking: " + base)
	o.line(cGrey, "  Folder:   "+dir)
	o.line(cGrey, "  Time:     "+time.Now().Format("Mon Jan 2 2006, 3:04 PM"))
	o.rule()

	var backups []BackupInfo
	var a *Analysis
	fail := func(headline, summary string) fileResult {
		res.Headline, res.Summary = headline, summary
		return res
	}

	// STEP 1
	o.step(1, "Protect your original file")
	st, err := os.Stat(path)
	if err != nil {
		o.bad("Banger Saver can't open this file: " + err.Error())
		return fail("Couldn't open this file.", "Banger Saver couldn't open "+base+": "+err.Error())
	}
	if st.IsDir() {
		o.bad("That's a folder, not a file.")
		return fail("That's a folder, not a file.", "Pick the .als file inside your project folder.")
	}
	o.ok("Your original file is only read, never changed. Any repair is saved as a new file next to it.")

	// STEP 2
	o.step(2, "Unpack test - is the file itself damaged?")
	o.dim("Reading " + humanBytes(st.Size()) + "...")
	lr, err := loadALS(path)
	if err != nil {
		o.bad("Banger Saver can't read this file: " + err.Error())
		return fail("Couldn't read this file.", "Banger Saver couldn't read "+base+": "+err.Error())
	}
	damagedWhy := ""
	if lr.Problem != "" {
		o.bad(lr.Problem)
		if lr.Kind == "notals" {
			o.blank()
			o.say("Pick the .als file inside your project folder (not a sample, preset, or zip).")
			res.Status = "notals"
			return fail("That's not an Ableton Live Set.", base+" isn't an Ableton project file. Pick the .als file inside your project folder - not a sample, preset or zip.")
		}
		damagedWhy = lr.Problem
	} else {
		o.ok(fmt.Sprintf("Unpacked fine (%s compressed, %s of project data).", humanBytes(st.Size()), humanBytes(int64(len(lr.Data)))))
		o.dim("Reading the project data...")
		a = analyze(lr.Data)
		switch {
		case a.ParseErr != nil:
			o.bad("The project data inside is cut off or scrambled: " + a.ParseErr.Error() + ".")
			damagedWhy = "The project data inside the file is cut off or scrambled."
		case a.RootTag != "Ableton":
			o.bad("This file contains data, but it isn't an Ableton Live Set.")
			res.Status = "notals"
			return fail("That's not an Ableton Live Set.", base+" contains data, but it isn't an Ableton project. Pick the .als file inside your project folder.")
		default:
			made := a.Creator
			if made == "" {
				made = "an unknown Live version"
			}
			o.ok(fmt.Sprintf("Readable: %s lines of project data, made with %s.", commas(a.Lines), made))
		}
	}

	if damagedWhy != "" {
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
		fillBackups(&res, backups)
		res.Headline = "This file is damaged."
		res.Summary = damagedWhy + " Banger Saver can't rebuild data that's missing from the file." + backupAdvice(&res)
		resultBox(o, &res, backups)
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
			s := fmt.Sprintf("%s: %s.", listWhere(ld), describeListGroup(ld.Items, ld.ID))
			o.item(s)
			res.Found = append(res.Found, s)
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
				s := fmt.Sprintf("%s: %s.", clipWhere(cp.Clip), describeNoteGroup(g))
				o.item(s)
				res.Found = append(res.Found, s)
			}
		}
	}
	if n := a.CounterOnlyClips(); n > 0 {
		s := fmt.Sprintf("%s a next-note-ID counter that is behind. Harmless right now, but it can create duplicates later, so it will be corrected too.",
			plural(n, "MIDI clip has", "MIDI clips have"))
		o.warn(s)
		res.Found = append(res.Found, s)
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
			s := fmt.Sprintf("%s used twice. Banger Saver can't fix this safely, because your automation is linked to these IDs.",
				plural(len(a.PointeeDups), "automation ID is", "automation IDs are"))
			o.bad(s)
			res.Found = append(res.Found, s)
			for i, pd := range a.PointeeDups {
				if i == 10 {
					o.item(fmt.Sprintf("...and %d more.", len(a.PointeeDups)-10))
					break
				}
				o.item(fmt.Sprintf("ID %s is used by: %s", pd.ID, strings.Join(pd.Tags, ", ")))
			}
		}
		if a.PointeeBehind() {
			s := fmt.Sprintf("Live's next-free automation ID counter (%d) is not above the highest ID in use (%d). This will be fixed.", a.NextPointee, a.PointeeMax)
			o.found(s)
			res.Found = append(res.Found, s)
		}
	}

	// STEP 6
	o.step(6, "Track layout (scenes, clip slots, sends)")
	if len(a.Layout) == 0 {
		o.ok(fmt.Sprintf("%s, %s, %s - everything lines up.", plural(len(a.Tracks), "track", "tracks"), plural(a.Returns, "return track", "return tracks"), plural(a.Scenes, "scene", "scenes")))
	} else {
		o.warn("Some things don't line up (Banger Saver only reports these, it doesn't change them):")
		for _, l := range a.Layout {
			o.item(l)
			res.Notes = append(res.Notes, l)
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
	saveErr := ""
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
			saveErr = "Banger Saver couldn't work out a safe repair for this file."
		} else {
			fixedData = applyEdits(lr.Data, plan.Edits)
			fixedPath := uniquePath(dir, song+"_fixed", ext)
			o.dim("Writing " + filepath.Base(fixedPath) + "...")
			if err := writeALS(fixedPath, fixedData); err != nil {
				o.bad("Couldn't save the repaired file next to the original: " + err.Error())
				o.say("Try copying the whole project folder to your Desktop and running Banger Saver on that copy.")
				saveErr = "Banger Saver couldn't save the repaired copy next to your original (" + err.Error() + "). Copy the whole project folder to your Desktop and try again."
				plan = nil
			} else {
				res.FixedPath = fixedPath
				o.fixed("Saved the repaired copy as: " + filepath.Base(fixedPath))
				for _, c := range plan.Changes {
					o.item(c)
				}
				res.Changes = plan.Changes
			}
		}
	}

	// STEP 9
	o.step(9, "Double-check the repaired file")
	if res.FixedPath == "" {
		o.skip("Nothing was repaired.")
	} else if verifyFixed(o, res.FixedPath, lr.Data, fixedData, plan, a) {
		res.Status = "fixed"
		res.LinesChanged = changedLines(lr.Data, plan.Edits)
		for _, n := range plan.Notes {
			o.warn(n)
		}
		res.Notes = append(res.Notes, plan.Notes...)
	} else {
		os.Remove(res.FixedPath)
		o.bad("The repaired file didn't pass the double-check, so Banger Saver deleted it to keep you safe.")
		res.FixedPath = ""
		res.Changes = nil
		saveErr = "The repaired copy didn't pass Banger Saver's double-check, so it was deleted to keep you safe."
	}

	switch {
	case res.Status == "fixed" && unfixable > 0:
		res.Status = "partial"
	case res.Status == "fixed":
	case saveErr != "":
		res.Status = "error"
	case a.Serious() > 0 || fixable > 0:
		res.Status = "unfixable"
	default:
		res.Status = "healthy"
	}
	fillBackups(&res, backups)
	describeResult(&res, a, saveErr)
	resultBox(o, &res, backups)
	if res.Status != "healthy" {
		res.ReportPath = writeReport(o, dir, song, log)
	}
	return
}

// What Banger Saver found and fixed, in one phrase.
func fixedPhrase(a *Analysis) string {
	var parts []string
	trackDups, listDups := 0, 0
	for _, ld := range a.ListDups {
		if ld.ParentTag == "Tracks" {
			trackDups++
		} else {
			listDups++
		}
	}
	if trackDups > 0 {
		parts = append(parts, plural(trackDups, "pair of tracks sharing an ID", "groups of tracks sharing an ID"))
	}
	if listDups > 0 {
		parts = append(parts, plural(listDups, "duplicate list ID", "duplicate list IDs"))
	}
	if n := a.NoteDupClips(); n > 0 {
		parts = append(parts, plural(n, "MIDI clip with notes sharing an ID", "MIDI clips with notes sharing an ID"))
	}
	if n := a.CounterOnlyClips(); n > 0 {
		parts = append(parts, plural(n, "note-ID counter that had fallen behind", "note-ID counters that had fallen behind"))
	}
	if a.PointeeBehind() {
		parts = append(parts, "an automation-ID counter that had fallen behind")
	}
	return joinAnd(parts)
}

func describeResult(res *fileResult, a *Analysis, saveErr string) {
	fixedName := filepath.Base(res.FixedPath)
	switch res.Status {
	case "fixed":
		res.Headline = "Fixed! Your banger is saved."
		res.Summary = fmt.Sprintf("Found %s - all fixed. Your repaired copy is saved next to the original as %s (only %s changed). Your original file is untouched.",
			fixedPhrase(a), fixedName, plural(res.LinesChanged, "line", "lines"))
	case "partial":
		res.Headline = "Partly fixed."
		res.Summary = fmt.Sprintf("Found %s - fixed, and saved as %s. But %s used twice, which Banger Saver can't fix safely. Try the repaired copy first.%s",
			fixedPhrase(a), fixedName, plural(len(a.PointeeDups), "automation ID is", "automation IDs are"), backupAdvice(res))
	case "healthy":
		res.Headline = "No problems found."
		res.Summary = res.Name + " passed all 9 checks, so nothing was changed. If Ableton still won't open it, try your newest backup, or contact Ableton Support with the exact error message."
	case "unfixable":
		res.Headline = "Can't repair this one automatically."
		res.Summary = fmt.Sprintf("%s used twice. Your automation is linked to these IDs, so fixing them by guesswork could scramble it. Your original is untouched.%s",
			plural(len(a.PointeeDups), "automation ID is", "automation IDs are"), backupAdvice(res))
	case "error":
		res.Headline = "Couldn't finish the repair."
		res.Summary = saveErr + " Your original is untouched."
	}
}

func backupAdvice(res *fileResult) string {
	switch {
	case res.FixableBackup != "":
		return " Your newest backup has a problem Banger Saver CAN fix - try that first, you'll lose the least work."
	case res.CleanBackup != "":
		return " Your newest clean backup (saved " + res.CleanBackupSaved + ") should open as-is."
	default:
		return " Try the newest file in the project's Backup folder."
	}
}

func fillBackups(res *fileResult, backups []BackupInfo) {
	for i := len(backups) - 1; i >= 0; i-- {
		if backups[i].State == "clean" {
			b := backups[i]
			res.CleanBackup, res.CleanBackupPath, res.CleanBackupSaved = b.Name, b.Path, when(b.Saved)
			break
		}
	}
	if len(backups) > 0 {
		nb := backups[len(backups)-1]
		if nb.State == "problem" && nb.Fixable {
			res.FixableBackup, res.FixableBackupPath, res.FixableBackupSaved = nb.Name, nb.Path, when(nb.Saved)
		}
	}
	if bs := listBackups(res.Path); len(bs) > 0 {
		res.NewestBackup, res.NewestBackupPath = bs[len(bs)-1].Name, bs[len(bs)-1].Path
	}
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
			o.wrap(cGreen, "    [CLEAN] ", label, "clean")
		case "problem":
			o.wrap(cYellow, "    [ BAD ] ", label+"- "+b.Detail, "oldbad")
		default:
			o.wrap(cRed, "    [ !!  ] ", label+"- "+b.Detail, "olddamaged")
		}
	}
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
		o.emit(Event{Ev: "line", N: o.curStep, Kind: "ok", Text: fmt.Sprintf("Newest clean backup: %s (saved %s)", b.Name, when(b.Saved))})
	} else {
		o.warn("None of the backups are clean.")
	}
	return backups
}

// The console's closing box: what happened and what to do now.
func resultBox(o *out, res *fileResult, backups []BackupInfo) {
	o.blank()
	o.rule()
	fallback := func(n int) int {
		if res.FixableBackup != "" {
			o.tell(fmt.Sprintf("%d. Least work lost: run Banger Saver on your newest backup, which has a problem it CAN fix:", n))
			o.tell("      " + bkp(res.FixableBackup) + "  (saved " + res.FixableBackupSaved + ")")
			n++
		}
		if res.CleanBackup != "" {
			o.tell(fmt.Sprintf("%d. Or open your newest clean backup:  %s", n, bkp(res.CleanBackup)))
			o.tell("   It's missing whatever you did after that save, but it should open as-is.")
		} else {
			o.tell(fmt.Sprintf("%d. Try the newest file in the project's Backup folder.", n))
		}
		return n + 1
	}
	switch res.Status {
	case "fixed", "partial":
		if res.Status == "fixed" {
			o.line(cBold+cGreen, "  RESULT: FIXED - your banger is saved")
		} else {
			o.line(cBold+cYellow, "  RESULT: PARTLY FIXED")
			o.tell("Some problems were repaired, but the duplicate automation IDs in step 5 are still there.")
		}
		o.blank()
		o.title("WHAT TO DO NOW")
		o.tell("1. Open this file in Ableton (it's in the same folder as your original, so all samples are found):")
		o.line(cBold, "      "+filepath.Base(res.FixedPath))
		o.tell("2. If it opens: save it, then bounce stems and back up the project, just in case.")
		o.tell("   Once you're happy, you can rename it back to your normal name.")
		o.tell("3. If Ableton still says it's corrupt:")
		if res.CleanBackup != "" {
			o.tell("   open your newest clean backup instead:  " + bkp(res.CleanBackup))
		} else {
			o.tell("   try the newest file in the project's Backup folder.")
		}
		o.tell("   You can also send the Banger Saver report and the original file to Ableton Support.")
	case "healthy":
		o.line(cBold+cGreen, "  RESULT: NO PROBLEMS FOUND")
		o.blank()
		o.tell("Banger Saver didn't find any of the problems it knows how to fix. Nothing was changed.")
		o.tell("If Ableton still won't open this file:")
		if res.NewestBackup != "" {
			o.tell("1. Try the newest backup:  " + bkp(res.NewestBackup))
		} else {
			o.tell("1. Try the newest file in the project's Backup folder.")
		}
		o.tell("2. Send the exact error message and the file to Ableton Support.")
	case "damaged":
		o.line(cBold+cRed, "  RESULT: THE FILE ITSELF IS DAMAGED")
		o.blank()
		o.tell("Part of the file is missing or scrambled, so there's nothing for Banger Saver to repair.")
		n := fallback(1)
		o.tell(fmt.Sprintf("%d. Send the original file to Ableton Support - they can sometimes recover more.", n))
	case "error":
		o.line(cBold+cRed, "  RESULT: COULDN'T FINISH THE REPAIR")
		o.blank()
		o.tell(res.Summary)
	default: // unfixable
		o.line(cBold+cYellow, "  RESULT: CAN'T BE REPAIRED AUTOMATICALLY")
		o.blank()
		o.tell("Banger Saver found a problem (see above) that it can't fix safely. Your original is untouched.")
		n := fallback(1)
		o.tell(fmt.Sprintf("%d. Send the original file and the Banger Saver report to Ableton Support.", n))
	}
	o.rule()
}

func writeReport(o *out, dir, song string, log *strings.Builder) string {
	p := filepath.Join(dir, "Banger Saver report - "+song+".txt")
	header := "BANGER SAVER v" + appVersion + " report\r\n" +
		"Bar numbers assume 4/4. Banger Saver never changes your original .als file.\r\n\r\n"
	if err := os.WriteFile(p, []byte(header+log.String()), 0o644); err != nil {
		o.line(cGrey, "  (Couldn't save the report file: "+err.Error()+")")
		return ""
	}
	o.line(cGrey, "  A copy of everything above was saved as: "+filepath.Base(p))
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
