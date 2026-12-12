# Contributing

## Setup

Install [mise](https://mise.jdx.dev), then run `mise install`. Fyne also needs a C compiler and, on Linux, some system libraries that mise can't install:

- **macOS:** Xcode Command Line Tools (`xcode-select --install`).
- **Linux (Debian/Ubuntu):** `sudo apt-get install gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`.
- **Windows:** nothing more; `mise install` brings the compiler (llvm-mingw). Set `CC=x86_64-w64-mingw32-clang`.

Run the app with `mise run start`, the tests with `mise run test`, and the linter with `mise run lint`. `mise run build` builds the app for your computer into `dist/`.

## Building

Packages are written to `dist/<version>/`, e.g. `dist/0.1.0/`.

| Task | Host |
|---|---|
| `mise run package:macos` | macOS only (needs Xcode Command Line Tools) |
| `mise run package:windows` | any, with Docker (zips and installers) |
| `mise run package:linux` | any, with Docker |
| `mise run package` | all of the above (macOS skipped on other hosts) |

### macOS signing

`package:macos` signs the app with the self-signed "Roger Code Signing" certificate, stored in `fnox.toml`. To package on your machine:

1. Run `mise run dev:import-cert` to import the certificate into your login keychain.
2. The first time you package, macOS asks for your login password. Click **Always Allow**.

Never replace the certificate: macOS would treat the app as a different one, and users would have to grant its permissions again.

### Testing updates

1. `APP_VERSION=0.0.9 mise run package:macos` (or another platform).
2. `mise run dev:updates:serve 0.0.9`
3. In another terminal, `mise run dev:updates:run-old`. On macOS it replaces `/Applications/Roger.app`.
4. Settings shows that 0.0.9 is ready to install. Click **Restart now**.

To test other cases:

- **Tampered update:** change a byte of a served package.
- **Move now:** pass `--outside-applications` to `dev:updates:run-old`.
- **Automatic check:** it runs at most once a day. Quit the app, run `mise run dev:updates:reset-check`, then relaunch it (or run `dev:updates:run-old` again). It checks about 2 s after it starts. To check straight away instead, click **Check now**.

### Testing permissions

macOS never asks apps started from Terminal for local network access or for folders such as Documents, and asks GoLand rather than the app when you run it from there. To test asking for them, package the app and open it from `/Applications`:

1. `mise run dev:open-packaged` packages the arm64 app, replaces `/Applications/Roger.app` with it and opens it. Pass `-f` to quit the app first if it's running.
2. The first launch explains why the app needs access. Click **Continue**, and macOS asks for it.
3. In the Browser, open Desktop, Documents or Downloads, a drive or a network volume, and macOS asks for that folder.

The packaged app is a release build, so it may download the latest release and install it when you quit. Run `dev:open-packaged` again to get your build back.

To start again, quit the app and run `mise run dev:reset-first-run`. It resets the app's answers and macOS's permissions, forgets the Expansion maker's workspace (its folder stays) and brings back the feedback line under the menu if it was dismissed. macOS can't reset local network access from the command line, so the task opens Privacy & Security, where you select the app under Local Network and click −.

### Testing several devices

On macOS, with Docker running, `mise run virtual-mpcs` runs a virtual MPC of each model, Gen 1 and Gen 2, that the app finds and pairs like real ones; it lists them by name, e.g. `x-se` or `one-g2`. To run only some, name them: `mise run virtual-mpcs x-se one-g2`. Each one's storage is mounted like that model's, with a USB drive, SAMPLES, plugged in; it starts empty on each run. It asks for your password. Press Ctrl-C to stop them.

To change one's state, from another terminal, run `mise run virtual-mpcs:set <model> <state>`:

- `off`: the Developer Panel is off.
- `keys`: SSH accepts only keys.
- `hang`: the MPC stops answering, as when it loses power.
- `on`: the Developer Panel is on (the default).

### Inspecting firmware images

With Docker running, these tasks read an MPC update image (`.img`, from MPC 3.4 on). Akai publishes one per generation of MPC for each version; keep them under their downloaded names in `.mise/firmware/data/<version>/` (e.g. `.mise/firmware/data/3.10.1/MPC-3.10.1-Gen1-update.img`), which git ignores. Each task takes the version and the generation, 1 or 2:

- `mise run firmware:info 3.10.1 1` shows the image's version, the models it installs on and its partitions.
- `mise run firmware:list 3.10.1 1` lists every file in its root filesystem, with modes, owners, sizes and checksums. To compare two images: `diff <(mise run -q firmware:list 3.10.1 1) <(mise run -q firmware:list 3.10.1 2)`.
- `mise run firmware:extract 3.10.1 1` puts its root filesystem in `.mise/firmware/data/3.10.1/extracted/MPC-3.10.1-Gen1-update/`. Gen 2 images keep the kernel and device trees in a boot partition of their own, which goes in a `-boot` folder next to it (`MPC-3.10.1-Gen2-update-boot/`), with its `kernel.fit` unpacked into `fit/`: the kernel, the initrd and each device tree, also decompiled to `.dts`. The files are yours, not root's, and on a disk that ignores case (macOS's default) a few names that differ only by case are lost; the task names them.

## Releasing

As you make user-facing changes, note them under `## [Unreleased]` in `CHANGELOG.md`. The app shows these notes too, so stick to Markdown it renders: headings, lists, bold, code and links, but no tables or images. Write menu paths with › (Settings › Updates), not →: the app's font lacks →, and its fallback draws the space after it too wide. To release, e.g. 0.1.0:

1. `mise run release:changelog 0.1.0` turns the Unreleased notes into the 0.1.0 section and offers to commit them.
2. From an up-to-date, clean `main`, `mise run release 0.1.0` runs the tests, shows the release notes and asks before it tags and pushes `v0.1.0`, then follows the Release workflow.

The workflow packages every platform and publishes a GitHub Release with the changelog section as its notes. To build the same packages locally, run `APP_VERSION=0.1.0 mise run package`.

### Update signing key

Releases are signed with the [minisign](https://jedisct1.github.io/minisign/) key `UPDATE_SIGNING_KEY`, whose public key is `internal/update/minisign.pub`. If it's lost, installed copies can't update anymore.

To rotate it:

1. Generate the new key, store it, and delete the file:
   ```sh
   minisign -G -W -p internal/update/minisign.next.pub -s new.key
   fnox set UPDATE_SIGNING_KEY_NEXT --from-file new.key
   rm new.key
   ```
2. Release, and wait until most users have that version: older copies won't trust the new key.
3. Switch to the new key:
   ```sh
   fnox get UPDATE_SIGNING_KEY_NEXT | fnox set UPDATE_SIGNING_KEY
   fnox remove UPDATE_SIGNING_KEY_NEXT
   mv internal/update/minisign.next.pub internal/update/minisign.pub
   ```

## Secrets

Secrets are encrypted with [age](https://age-encryption.org) in `fnox.toml`, and read with [fnox](https://fnox.jdx.dev), e.g. `fnox get MACOS_CERT_PASSWORD`. You decrypt them with your age key at `.mise/age.txt`; CI uses its own, in the `FNOX_AGE_KEY` repository secret. Keep a backup of your key: if every maintainer's key is lost, so are the secrets.

To give someone access:

1. They run `age-keygen -o .mise/age.txt`.
2. Add the public key it prints to `recipients` in `fnox.toml`.
3. Run `fnox reencrypt -p age`.

To replace the CI key:

1. Generate a new key with `age-keygen -o key.txt`.
2. In `recipients`, replace the old CI public key with the new one, then run `fnox reencrypt -p age`.
3. Run `gh secret set FNOX_AGE_KEY < key.txt`, then delete `key.txt`.
