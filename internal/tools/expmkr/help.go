package expmkr

import "github.com/psrpinto/roger/internal/ui/help"

// HelpPages are the Expansion maker's help: what's in a workspace, how packs
// are laid out, how samples go on pads and how expansions are made.
var HelpPages = []help.Page{
	{Title: "Workspace", Text: "Your workspace is a folder, shown in Settings › Expansion maker. There you can choose another one, or reset this one: restore config.yaml, kit.xpm and expansion.xml to their defaults, empty Output, remove the example packs, or forget it to set up another. Your own packs in Kits are never touched.\n\nThe workspace has:\n\n" +
		"- **Kits**: your sample packs. Each folder in Kits is a pack, and becomes one expansion.\n" +
		"- **Output**: the finished expansions.\n" +
		"- **config.yaml**: the settings that decide which pad each sample goes on. See Pads.\n" +
		"- **kit.xpm**: the drum program every program made starts from, with its pad colours and other settings. To use your own, export a drum program from your MPC and save it here as kit.xpm.\n" +
		"- **expansion.xml**: the template for each expansion's details, such as its title and description."},
	{Title: "Packs and kits", Text: "A pack is a folder in Kits. Each folder of WAV files inside it is a kit, with one sample per pad. A kit should have 16 samples: if it has more, the extra ones are left out.\n\n" +
		"In a big pack, you can sort the kits into group folders. To give the expansion a cover, put an image (PNG, JPEG or BMP) in the pack's folder.\n\n" +
		"```\nKits/\n  MyPack/\n    Cover.png\n    Kit 1/\n      Kick.wav\n      Snare.wav\n  MyGroupedPack/\n    Group A/\n      Kit 1/\n        Kick.wav\n```"},
	{Title: "Pads", Text: "Each sample goes on a pad for its type (kick, snare, hi-hat and so on), which is read from its file name. Samples that don't fit any pad, or whose pads are taken, go on the pads still empty. Samples with lo or low in their name go first, and those with hi or high last, so toms go from low to high.\n\n" +
		"The types and pads are set in the workspace's config.yaml. To go back to the defaults, reset the workspace in Settings.\n\n" +
		"**drum_types** lists the types, each with the words that identify it. A sample is of a type when its file name contains one of those words, in upper or lower case:\n\n" +
		"```\ndrum_types:\n  - name: Kick\n    tokens: [kick, kik, bass drum, bd]\n  - name: Snare\n    tokens: [snare, snr, sd]\n```\n\n" +
		"**pad_layout** lists the 16 pads in order, with the types each one takes. A pad gets its first type if the kit has a sample of it, and otherwise the next. Use the names from drum_types:\n\n" +
		"```\npad_layout:\n  - [Kick]          # pad 1\n  - [Snare, Clap]   # pad 2: a snare, or a clap if there's none\n```"},
	{Title: "Making expansions", Text: "Select packs in Kits, or open a pack, to see its kits in the preview. Check which pad each sample went on, then click Make expansions. Each pack's expansion is made in a folder of its own in Output. Making it again replaces that folder, so kits renamed or removed since leave nothing behind.\n\n" +
		"To use the expansions, copy their folders from Output to the Expansions folder on your MPC, on its internal storage or a drive plugged into it.\n\n" +
		"Each expansion has:\n\n" +
		"- A drum program for each kit.\n" +
		"- Multikit programs, which hold up to 8 kits each, one per pad bank: one set for each group, or for the whole pack if it has no groups.\n" +
		"- An audio preview of each program, played in the MPC's browser.\n" +
		"- The pack's cover image, if it has one."},
}
