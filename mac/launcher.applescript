-- Banger Saver for Mac: the app you double-click.
-- Double-click: shows a "Choose a File" window.
-- Drop .als files or a project folder on the icon: checks those.
-- Either way, the checker (Contents/Resources/banger-saver) runs in a
-- Terminal window so you can watch every step, just like on Windows.

on run
	try
		set picked to choose file with prompt "Banger Saver - pick the Ableton Live Set (.als) that won't open" with multiple selections allowed
	on error number -128
		return -- Cancel
	end try
	runChecker(picked)
end run

on open droppedItems
	runChecker(droppedItems)
end open

on runChecker(theItems)
	if (count of theItems) is 0 then return
	set cliSource to POSIX path of (path to resource "banger-saver")

	-- Work from a private temp folder, so the app also works when macOS runs it
	-- from a read-only location.
	set workDir to do shell script "mktemp -d \"${TMPDIR:-/tmp}/bangersaver.XXXXXX\""
	set cli to workDir & "/banger-saver"
	do shell script "cat " & quoted form of cliSource & " > " & quoted form of cli & " && chmod 755 " & quoted form of cli

	set args to ""
	repeat with f in theItems
		set args to args & " " & quoted form of (POSIX path of f)
	end repeat

	set cmdFile to workDir & "/Banger Saver.command"
	set body to "#!/bin/sh" & linefeed & ¬
		"clear" & linefeed & ¬
		quoted form of cli & args & linefeed & ¬
		"rm -rf " & quoted form of workDir & linefeed
	set fh to open for access (POSIX file cmdFile) with write permission
	try
		set eof of fh to 0
		write body to fh as «class utf8»
	end try
	close access fh
	do shell script "chmod 755 " & quoted form of cmdFile
	do shell script "open -a Terminal " & quoted form of cmdFile
end runChecker
