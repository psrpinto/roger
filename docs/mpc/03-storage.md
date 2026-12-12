# 3. Storage

Mounts come from the update images' mount units and generators. What the areas contain comes from a running device *(observed)*, since content isn't in the images.

## 3.1 Overview

| Area | Path | Mode | Holds | In the update image |
|---|---|---|---|---|
| Root filesystem | `/` | ro | the operating system and the MPC application | yes: replaced whole by each update |
| System data | `/data` | rw | settings, SSH access, licences, persistent system state | no: kept |
| User content | `/sdcard`, `/storage` or `/nvme`, by model | rw | projects, samples, expansions, plugin content | no: kept |
| Factory content | `/synths`, on models that have it | ro | factory instruments and patterns | no (XL and Live III update it themselves, [§3.3.2](#332-gen-2)) |
| Removable drives | `/media/<label>` | rw | USB drives and cards | no |

## 3.2 System mounts

| Mount | Source | Mode | Gen 1 | Gen 2 |
|---|---|---|---|---|
| `/` | root partition | ro | ext4 | ext4 under dm-verity |
| `/data` | eMMC partition, by PARTUUID | rw | ✓ | ✓ |
| `/etc` | overlay, upper `/data/system/etc/overlay` | rw | ✓ | none: `/etc` is the read-only rootfs |
| `/etc` (second) | overlay, lower `/usr/lib/az0x/user-access/etc-overlay:/etc`; only while the Developer Panel is on ([§4.4](04-access.md#44-what-the-developer-panel-changes)) | ro | ✓ | ✓ |
| `/var` | overlay, upper `/data/system/var/overlay` | rw | ✓ | none: `/var` is the read-only rootfs |
| `/var/lib` | bind of `/data/system/var-lib` | rw | | ✓ |
| `/var/volatile`, `/srv` | tmpfs; `/srv` an overlay with a volatile upper | rw | ✓ | ✓ |
| `/factory` | eMMC partition (made by `az0x-factory-mkfs`) | rw | | ✓ |
| `/media`, `/secure-media` | tmpfs, mode 1777 | rw | ✓ | ✓ |
| `/tmp`, `/run`, `/dev/shm` | tmpfs | rw | ✓ | ✓ |
| `/etc/machine-id` | bind of `/run/machine-id` (`az01-machine-id`) | ro | ✓ | |

So **on Gen 2 only `/data`, `/var/lib` and `/factory` keep system writes** across reboots; `/etc` and the rest of `/var` can't be changed persistently (beyond the Developer Panel's own overlay).

`/etc/fstab` is identical in both, listing only `/`, `/proc`, `/dev/pts`, `/run` and `/var/volatile`. All other mounts are systemd units and generators; the model-specific ones check flags in the device tree (`/sys/firmware/devicetree/base/chosen/inmusic,<flag>`). Partition sources are listed in [Annex B.1](annex-b-listings.md#b1-partitions).

## 3.3 Mounts by model

The MPC application has every candidate path compiled in (`/sdcard`, `/storage`, `/nvme`, `/synths`, `/content`, `/media/acvs-content`, `/media/az01-internal-sd`, …), in both generations.

### 3.3.1 Gen 1

| Models | Flags | User content | Factory content |
|---|---|---|---|
| X, Live, Live II | `internal-sd-fitted` | `/sdcard` (internal SD card), bound at `/media/az01-internal-sd` | not mounted; location unknown |
| X SE, Key 61 | `internal-sd-fitted`, `acvs-emmc-synths` | `/sdcard` (internal SD card), bound at `/media/az01-internal-sd` | `/synths` (eMMC, ro), bound at `/media/acvs-synths` |
| One, Key 37 | `acvs-emmc-content` | `/storage` (eMMC partition), bound at `/media/acvs-content` | not mounted |
| One+ | `acvs-emmc-content` | `/storage`: an overlay of the eMMC partition (ro, at `/storage-lower`) and `/data/system/acvs-content.img` (`/data`'s size minus 2 GB), bound at `/media/acvs-content` | not mounted |

- **`/storage`** is mounted by the generator `acva-emmc-content-generator`; `acvs-content-resize` grows it to fill its partition.
- **`/media/acvs-content`** always binds `/storage`. On models without user content there, that is the rootfs's empty `/storage` folder: mounted, but empty.
- **`/data`** is also bound at `/media/az01-internal` on every Gen 1 model.
- **`/sdcard`** on One, One+ and Key 37 is the rootfs's empty, read-only folder.

### 3.3.2 Gen 2

| Models | Flags | User content | Factory content |
|---|---|---|---|
| XL, Live III | `nvme-fitted` | `/nvme` (NVMe partition 2) | `/synths` (NVMe partition 1, ro) |
| One (Gen 2), Key 37 (Gen 2), Force (Gen 2) | `acvs-loopback-content`, `emmc-synths` | `/storage` (**exFAT**): the partition inside `/data/user-storage-image` | `/synths` (eMMC, ro) |

- **`/data/user-storage-image`** is an image file of `/data`'s size minus 2 GB, set up by `acvs-user-partition` (`setup-acvs-user-partition.sh`): a GPT disk with one exFAT partition named "MPC User" (or "Force User"), attached with `losetup --partscan` and mounted by its fixed PARTUUID.
- **`/synths`** is mounted by the generator `az04-synths-generator`. On XL and Live III, `acvg-nvme-update` unpacks factory content updates into it from `/usr/share/Akai/Content/acvg-nvme-update-image.tar.gz` before the MPC application starts.
- **No Gen 2 model has an internal SD card**, so `/sdcard` is always the rootfs's empty folder.
- **None of Gen 1's `/media/az01-*` and `/media/acvs-*` binds exist** ([§3.8](#38-paths-by-alias)).
- A `/content` mount waits on an `emmc-content` flag that no Gen 2 device tree sets.

## 3.4 Root filesystem

| | Gen 1 | Gen 2 |
|---|---|---|
| Size | ext4, 453 MB, nearly full *(observed)* | ext4, 699 MB, of which 677 MB is data under dm-verity |
| `boot` | the kernel (`zImage`), one device tree per model ([Annex B.2.1](annex-b-listings.md#b21-gen-1)), `boot.scr.uimg` | empty: the kernel is in the `boot` partition |
| `opt` | `ramfs-update.squashfs` (3.7 MB; presumably the updater's environment) | empty |
| Empty mount points | `sdcard`, `storage`, `storage-lower`, `synths` | `sdcard`, `storage`, `synths`, `nvme`, `content`, `factory` |

Common to both: `bin`, `lib` and `sbin` link into `usr`; `root` (mode 700) holds `.profile` and `.ssh/` ([§4.2](04-access.md#42-logging-in)); `home` and `mnt` are empty; `lost+found` (mode 700) is at the top of every ext4 filesystem.

## 3.5 User content

*(observed)* The layout below was seen in a Gen 1 MPC's `/sdcard`. Every model is expected to use it, wherever its user content is mounted **(unverified)**.

| Entry | Contents |
|---|---|
| `Demos/` | `Demos/` (12 demo projects, each `<name>_[ProjectData]`), `Templates/` (12 `<genre> Template_[ProjectData]`), `Expansion.xml`, `NewProjectDialog.json`. Owner 1000:1000 |
| `Expansions/` | installed expansions; the factory ones are `Clips/`, `Instruments/` and `The Vault 2/`, each with a `[Previews]/` folder |
| `Features/` | `Akai Professional - Assets - FactoryOscillators/`: `SingleCycles/`, `Wavetables/` |
| `MPC Documents/` | the user's documents (below) |
| `MPC-Documents-factory.tar` | 40 KB: the default layout of `MPC Documents/` |
| `Splice/` | Splice sync; empty |
| `Synths/` | plugin content ([§6.3](06-application.md#63-plugins-and-content)), and the shared GUI assets `AIR Components/` and `Generic/` |

**`MPC Documents/`**, as shipped in `MPC-Documents-factory.tar`:

| Folder | Contents |
|---|---|
| `Arp Patterns/`, `Expansions/`, `Programs/`, `Progressions/`, `Projects/`, `Samples/`, `Sequences/`, `Tracks/` | empty |
| `Midi Learn/` | `global-mapping.xmm` |
| `Plugin Presets/` | `Instruments/` (`AIR Music Technology - MPC - OPx-4/`, `… - Stage EP/`), `Insert Effects/` |
| `Products/` | a `Products` file |

`Exports/`, `FX Racks/`, `InstrumentPresets/`, `Templates/` and `Temporary Files/` appear in use, presumably made by the MPC application as needed **(unverified)**.

**Filesystem:** Gen 2's `/storage` is exFAT, so Unix modes and links don't work there. Gen 1's internal SD card is ext4 *(observed)*. The others' filesystems are unknown.

## 3.6 Factory content

*(observed)* As seen on a Gen 1 MPC, mostly owned 1000:1000. Other models' factory content may differ.

| Entry | Contents |
|---|---|
| `Arp Patterns/` | `Ignite/` (16 categories), `HybridPhrases/` (7), `Xpand Phrases/` (11) |
| `Synths/` | 16 plugin folders (e.g. `AIR Music Technology - MPC - Hype`, `… - OPx-4`, `… - Mellotron`, `WayOutWare - MPC - Odyssey`), laid out as in user content, plus `Generic/` |

## 3.7 System data

Paths are the same in both generations unless marked. Those not set up by the images (`Settings/`, `sentry/`, `softwareunlock/`, `productiontest/`) were seen on a Gen 1 MPC *(observed)*.

| Path | Contents | Sensitive |
|---|---|---|
| `Settings/MPC/` | MPC application settings ([§6.2](06-application.md#62-settings-files)) | yes |
| `az01-update.img` | Gen 1: the last downloaded update image *(observed)* ([§7.1](07-firmware.md#71-update-images)). Gen 2's name is unknown | |
| `ssh/` | `authorized_keys`, `sshd_config.d/allow-access.conf`; only while the Developer Panel is on ([§4](04-access.md)) | |
| `root/` | `profile`, run at login ([§4.2](04-access.md#42-logging-in)) | |
| `system/etc/` | Gen 1: upper (`overlay/`) and work (`.work/`) directories of the `/etc` overlay | |
| `system/var/` | Gen 1: the same for the `/var` overlay (below) | **yes** |
| `system/var-lib/` | Gen 2: `/var/lib` (below) | **yes** |
| `system/acvs-content.img`, `system/acvs-content/` | Gen 1 One+: the upper layer of `/storage` | |
| `user-storage-image` | Gen 2 One, Key 37, Force: the disk image holding `/storage` | |
| `sentry/` | crash reports (`.sentry-db/`, mode 700) | |
| `softwareunlock/` | licence and unlock data (`2.1.0/`, `SESSION`) | **yes** |
| `productiontest/` | factory test folders, empty: `externalsd`, `internalflash`, `internalsd`, `sata`, `usb1`, `usb2` | |

**Persistent `/var/lib`** (Gen 1: `system/var/overlay/lib/`; Gen 2: `system/var-lib/`) holds Wi-Fi networks and keys (`connman/`), Bluetooth pairings (`bluetooth/`) and the user-defined device name (`inMusic/<GUID>/DCS_UserDefinedDeviceName.var`) *(observed)*. On Gen 1, the `/var` overlay also holds `AppSettings.ini`, logs and the application's temporary files (`tmp/filmstrips/`); where Gen 2 keeps those is unknown.

## 3.8 Paths by alias

Gen 1 mounts some areas twice. Gen 2 has none of these aliases.

| Primary | Alias (Gen 1) |
|---|---|
| `/data` | `/media/az01-internal` |
| `/sdcard` | `/media/az01-internal-sd` |
| `/synths` | `/media/acvs-synths` |
| `/storage` | `/media/acvs-content` |

A client listing removable drives under `/media` must skip these.

## 3.9 Removable drives

Drives are mounted by `edisksd` (controlled with `edisksctl`; both generations). *(observed)* An exFAT USB drive on a Gen 1 MPC mounted at **`/media/<label>`**, directly under `/media`, with:

- **Mount options:** `rw,nosuid,nodev,noexec,relatime,nosymfollow,fmask=0022,dmask=0022,iocharset=utf8,errors=remount-ro`.
- **`noexec`:** nothing on the drive can be executed.
- **`nosymfollow`:** the kernel does not follow symbolic links on the drive.
- **Ownership:** every file and folder shows as root's, mode 755.
- **Speed:** walking a large drive (`find` over 1 TB) takes minutes.

exFAT and FAT, used by most drives and by Gen 2's `/storage` ([§3.3.2](#332-gen-2)), ignore the case of names and refuse `" * / : < > ? \ |` in them. Over SFTP, both make some operations fail ([§4.8](04-access.md#48-sftp)).

How unlabelled drives are named, how SD cards and other filesystems mount, and whether Gen 2 behaves the same are unknown ([Annex C](annex-c-open-questions.md)).

## 3.10 Ownership and permissions

- **Factory content** keeps the owner **1000:1000**, which no account has: most of `/synths`, and `Demos/` in user content.
- **Everything else** is root's. Files are mostly 644 or 755, folders 755 or 775.
- Every write over SSH or SFTP is made as root.
- On exFAT (removable drives, Gen 2's `/storage`), owners and modes are fixed by the mount options, and links can't be made.
