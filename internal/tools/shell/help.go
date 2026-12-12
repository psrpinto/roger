package shell

import "github.com/psrpinto/roger/internal/ui/help"

// HelpPages are the shell's help.
var HelpPages = []help.Page{
	{Title: "Shell", Text: "The shell runs on your MPC, logged in as root, its administrator. It's BusyBox's shell, with the usual commands, such as ls, cd, cp and cat, in their simpler forms.\n\n" +
		"As root, you can change anything on your MPC, including what it needs to start. Changing or deleting system files can stop it from working, so only run commands you understand.\n\n" +
		"The shell keeps running while you use other tools, and ends when the connection to your MPC does. You can then start a new one.\n\n" +
		"You can also log in from your own terminal while the Developer Panel is on: run **ssh root@** followed by your MPC's address, as Devices shows it."},
	{Title: "Keys", Text: "Keys go to the shell, Esc included.\n\n" +
		"- **⌘[** on a Mac, **Ctrl+[** on Windows and Linux: back to the menu of tools. On Windows and Linux, the shell doesn't get Ctrl+[ as Esc.\n" +
		"- **⌘,** (Ctrl+,): Settings."},
}
