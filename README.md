# Roger

## Install

### macOS

Download for [Apple silicon](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-macos-arm64.dmg) or [Intel](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-macos-amd64.dmg) (macOS 13 or later), and drag the app to Applications. Keep it there, or it can't update itself.

The app isn't signed with a paid Apple certificate, so macOS blocks it the first time you open it. Click **Done**, then go to **System Settings › Privacy & Security** and click **Open Anyway**. You only do this once.

### Windows

Download the installer for [x64](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-windows-amd64-setup.exe) or [Arm](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-windows-arm64-setup.exe) (Windows 10 or later) and run it. It installs the app for your user only, without asking for administrator rights.

The installer isn't signed, so Windows shows **Windows protected your PC**. Click **More info**, then **Run anyway**. You only do this once.

To use the app without installing it, download the [x64](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-windows-amd64.zip) or [Arm](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-windows-arm64.zip) zip instead, and extract it to a folder you can write to without being an administrator, such as `%LOCALAPPDATA%\Programs`. In Program Files it can't update itself.

### Linux

Download for [x86_64](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-linux-amd64.tar.xz) or [aarch64](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-linux-arm64.tar.xz), extract it, and run `make user-install`. With `sudo make install` it can't update itself.

## Expansion maker

The Expansion maker tool turns drum sample packs into MPC Expansions. It works in a workspace folder you choose, which holds:

- `Kits/`: your packs. Each folder in it is a pack, made into an expansion of its own.
- `Output/`: the expansions made from them. Copy their folders to the `Expansions` folder on your MPC's internal storage or a drive plugged into it.
- `config.yaml`: how samples are told apart by their names, and which pads they go on.
- `kit.xpm`: the program every program is made from. To keep your own pad colours and settings, export a drum program from your MPC and save it under this name.
- `expansion.xml`: the template of each expansion's details.

In a pack, each folder of WAV files is a kit, and kits can also be grouped, a folder for each group. A kit with more than 16 samples keeps only 16. An image in a pack's folder (PNG, JPEG or BMP) becomes the expansion's cover.

```
Kits/
  MyPack/
    Cover.png
    Kit 1/
      Kick.wav
      Snare.wav
  MyGroupedPack/
    Group A/
      Kit 1/
        Kick.wav
```

### config.yaml

`drum_types` lists the drum types and the words that tell them apart. A sample whose name contains one of a type's words (in any case) is of that type:

```yaml
drum_types:
  - name: Kick
    tokens: [kick, kik, bass drum, bd]
  - name: Snare
    tokens: [snare, snr, sd]
```

`pad_layout` lists the 16 pads in order, each with the types it takes, the first preferred and the rest used when there's none of it. The names must be ones `drum_types` defines:

```yaml
pad_layout:
  - [Kick]          # pad 1
  - [Snare, Clap]   # pad 2: a snare, or a clap if there's none
```

Samples left over, of no type or of a type no pad took, fill the pads left empty.
