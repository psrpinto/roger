# Changelog

All notable changes to the app are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- Lists the MPCs it finds on your network, from the Devices button next to Settings.
- Pair the MPCs you use from Devices, like Bluetooth devices: they're remembered, and one of them is active, listed first. When only one is paired, it's the active one. Pairing happens on the device's card: it shows how to turn on the MPC's Developer Panel, which the app connects through, and finishes once the app can connect. Nothing changes on the MPC.
- If your MPC isn't listed, pair it by its address, and give it a name, from the bottom of Devices, which also reminds you that the MPC must be on the same network as the device the app runs on.
- A paired MPC's card says when support for its model is experimental: every model but the MPC X, X SE, Live, Live II and Key 61.
- Rename a paired MPC from its card. The name you give it stays, whatever the MPC advertises.
- Stays connected to the active MPC, and reconnects when it comes back. Its card, and the Devices button, show whether it's connected, and why not.
- If your MPC asks for an SSH key or a password, the app says so, and how to restore the Developer Panel's default login (root, no password): SSH keys and passwords aren't supported yet.
- The main screen is a menu of the app's tools, like the MPC's own Menu. Each opens in the window, and Back returns to the menu. The View menu opens them too, with ⌘1, ⌘2 and so on (Ctrl on Windows and Linux).
- While the app isn't connected to an MPC, the main screen fades the tools that need one, which don't open until it is, and says so under them, with a button that opens Devices, which says why it isn't connected. Tools that work without an MPC open either way, and local network access is asked for only in Devices. A tool that needs the MPC says, once opened, how to connect one, or why the active MPC isn't connected and what to do about it.
- Each tool has help, from the ? next to Settings in the top bar, or from the Help menu while the tool is open. Close it from the × at its top, a click outside it or Esc.
- Send feedback from the button in the top bar, Help › Send Feedback…, Settings › Feedback or the bottom of the main screen: report a bug, propose a feature or ask for help on the project's GitHub Discussions, with the app's version, your system and its version, and your MPC's model filled in. The card of an MPC whose support is experimental offers it too. Dismiss the line at the bottom of the main screen with its ×; Settings › Feedback stays.
- A shell on your MPC, the Shell tool. It keeps running while you're elsewhere in the app, until the app disconnects. Type `exit` to end it, and start a new one from the button below it.
- A file manager, the Browser tool: this device's files and your MPC's side by side. Copy files and folders either way by dragging them from one side to the other (onto a folder to copy them into it), or drop them on the window to copy them to the MPC. Drag them onto a folder on the same side, or onto a folder in the path above, to move them there. Create folders, and rename and delete files, on either side. Select several items with ⌘-click or Shift-click, or all of them with ⌘A (Ctrl on Windows and Linux), to copy or delete them together. The arrow keys move the selection, and with Shift held, grow or shrink it. Press F5 to copy what's selected to the other side, F2 to rename the item selected, Delete to delete what's selected (on a Mac, delete, ⌦ or ⌘⌫), and ⇧⌘N (Ctrl+Shift+N on Windows and Linux) or F7 to create a folder. Right-click an item (or Control-click on macOS) to copy it to the other side, rename it or delete it, or an empty part of the list to create a folder or refresh it. ⌃↩ (Control-Return), Shift+F10 or the Menu key show that menu for what's selected. A status bar under each side shows the path of the folder shown, and says when it's read-only. On the MPC, it shows only its internal storage, wherever the model keeps it, its factory content (read-only) on models that have it, and the drives plugged into it, chosen from the menu on the first folder of its path; to see everything else, turn on system files in Settings › Browser. It goes through the same connection as everything else, so there's nothing more to turn on on the MPC. Files and folders dropped together are copied as one, after a single question about any already there. A copy that takes more than a moment shows its progress, with Cancel, in Activity, as does a copy that failed. Renaming an item to change only the case of its name works on drives that ignore case, such as most USB drives, and when a name fails because of characters such a drive may not accept, the message says which.
- An expansion maker, the Expansion maker tool, which turns drum sample packs into MPC Expansions on this device, with or without an MPC connected. It works in a workspace folder: the first time, it offers to make one on your Desktop, or to set up a folder you choose, adding what a workspace needs and changing nothing already there. The workspace's files show as in the Browser, starting in its Kits folder, where your packs go, one folder each: drop their folders on the window to copy them there, or make example packs to see how they're laid out. Select packs in Kits, or open one, and a preview next to the files shows each kit's 16 pads; make the expansions from there, in the workspace's Output folder. Each has a program of each kit, a Multikit program of each group of kits, an audio preview of each program and a cover from an image in the pack's folder. Samples go on pads by their type, read from their names: the workspace's config.yaml sets the types and their pads, and its kit.xpm the programs' pad colours and settings. Copy the expansions to the Expansions folder on your MPC.
- Activity, a button in the top bar, lists what the tools have done since the app opened: copies and expansions under way, with their progress and Cancel, and what came of those that ended. Work that takes more than a moment also shows on a card in the corner of the window, wherever you are in the app; a success goes after a few seconds, and a problem stays until you dismiss it, marking the button until you've seen it.
- In the app's dialogs, the arrow keys move between the buttons, a ring shows which one is chosen, and Return presses it. A question opens with its answer chosen, so Return confirms and Esc cancels.
- Settings has a section for each tool, under Tools. Opened from a tool, it shows that tool's settings, and Back returns to wherever you opened Settings from.
- On macOS, the app explains why it needs local network access before macOS asks for it, and how to turn it on in System Settings if it was refused. Settings › Permissions shows whether access is allowed.
- On macOS, when you refuse the Browser access to a folder macOS protects (Desktop, Documents, Downloads, drives and network volumes), it says how to allow it, with a button that opens System Settings › Files and Folders. Settings › Permissions shows macOS's answer for each of these folders.

### Changed
- On macOS, the app now says it needs macOS 13 or later.

## [0.0.6] - 2026-11-29

### Added
- A Windows installer. It installs the app for your user, adds it to the Start menu, and lets you uninstall it from Settings › Apps.

### Changed
- A new look: dark graphite with a red accent, or a light version when your computer uses light mode.

## [0.0.5] - 2026-11-28

### Changed
- Checks for updates 2 seconds after the app opens, instead of 10.

## [0.0.4] - 2026-11-28

### Added
- Release notes in the app. Open them from **Release notes** in Settings › Updates: they show what's new in that update and in every version since yours, and the notes of earlier versions.
- Open Settings with ⌘, on macOS, or Ctrl+, on Windows and Linux.
- Go back with Esc, or with View › Back (⌘[ on macOS, Ctrl+[ on Windows and Linux).

### Changed
- No longer switches to Settings when it finds an update. A dot on the Settings button shows that one is waiting.
- Settings has a sidebar, with a section for Updates and one for About.

### Fixed
- An update that the app can't install by itself (because it isn't in Applications, or can't write where it's installed) is shown again after you reopen the app, instead of only after the next daily check.

## [0.0.3] - 2026-11-28

If you have 0.0.2 or earlier, download this version yourself once: from then on, the app updates itself.

### Added
- Automatic updates. The app checks for a new version once a day, downloads it in the background, and installs it when you restart or quit. Updates are verified before they're installed.
- Settings, from the button in the top bar or the "Settings…" menu item. Updates shows your version and has **Check now** and a switch to turn off automatic checks. About shows the version, build, licence and source.
- Releases include a signed update manifest (`release.json`).

## [0.0.2] - 2026-11-28

### Fixed
- macOS: the app is no longer reported as "damaged" when opened from a downloaded DMG.

## [0.0.1] - 2026-11-28

### Added
- First release.
- Packages for macOS (Intel and Apple silicon), Windows and Linux (x64 and ARM64).
