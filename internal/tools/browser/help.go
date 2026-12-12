package browser

import "github.com/psrpinto/roger/internal/ui/help"

// HelpPages are the Browser's help: its places, selecting, copying and
// moving, and its keys.
var HelpPages = []help.Page{
	{Title: "Places", Text: "The Browser has two panes: This device on the left, and your MPC on the right.\n\n" +
		"Above the MPC's files, the first crumb is the place you're in. When the MPC has more than one, click it to choose another:\n\n" +
		"- **Internal storage**: your MPC's own storage.\n" +
		"- **Factory content**: the sounds that came with your MPC. You can copy from it, but not change it.\n" +
		"- Each drive plugged into your MPC, such as a USB drive or an SD card.\n\n" +
		"The rest of the MPC is hidden, so that nothing it needs is changed by accident. To see it, turn on Settings › Browser › Show the MPC's system files.\n\n" +
		"The bar under each pane shows the full path of the folder it shows, and says when you can't change that folder."},
	{Title: "Selecting", Text: "Click an item to select it. Double-click a folder, or select it and press Return, to open it.\n\n" +
		"- **⌘-click** (Ctrl-click on Windows and Linux) adds an item to the selection, or takes it out.\n" +
		"- **Shift-click** selects everything from the last item clicked.\n" +
		"- **⌘A** (Ctrl+A) selects everything.\n" +
		"- The **arrow keys** move the selection. With Shift, they grow or shrink it.\n\n" +
		"Right-click an item for what you can do with it, or empty space to make a folder or refresh."},
	{Title: "Copying and moving", Text: "To copy, drag items from one pane to the other: onto a folder or a crumb to copy them there, or anywhere else in the pane to copy them to the folder it shows. F5 copies what's selected to the other pane's folder.\n\n" +
		"You can also drop files on the window from your computer's file manager. They're copied to the MPC's folder.\n\n" +
		"Dragging within a pane moves items instead, into the folder you drop them on. Items can only be moved within a drive.\n\n" +
		"If an item is already there, you're asked whether to replace it. Replacing a folder merges the two: files with the same names are replaced, and the others are kept.\n\n" +
		"Most USB drives, and the storage of some MPCs, don't accept these characters in names: `: * ? \" < > | \\`. Rename items that have them before you copy them there.\n\n" +
		"Copies show in Activity, from its button in the top bar, where you can also cancel them."},
	{Title: "Keys", Text: "- **Return**: open the folder selected.\n" +
		"- **F2**: rename.\n" +
		"- **⌫** or **⌦** on a Mac, **Delete** on Windows and Linux: delete.\n" +
		"- **F5**: copy to the other pane.\n" +
		"- **⇧⌘N** (Ctrl+Shift+N) or **F7**: new folder.\n" +
		"- **Control-Return** on a Mac, **Shift+F10** or the **Menu** key elsewhere: the menu of what's selected, as a right-click shows it.\n" +
		"- **⌘[** (Ctrl+[) or **Esc**: back to the menu of tools."},
}
