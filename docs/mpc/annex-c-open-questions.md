# Annex C. Open questions

| Topic | Question | See |
|---|---|---|
| Models | Which Gen 1 USB ID belongs to which model | [§1.3](01-models.md#13-identifiers) |
| Storage | Whether the per-model layouts read from the images hold on devices, and whether every model's user content has the layout observed on Gen 1 | [§3.3](03-storage.md#33-mounts-by-model), [§3.5](03-storage.md#35-user-content) |
| Storage | Where X, Live and Live II keep factory content, with no `/synths` mount | [§3.3.1](03-storage.md#331-gen-1) |
| Storage | Whether `MPC Documents` is a folder by default, and which of its subfolders the application creates | [§3.5](03-storage.md#35-user-content) |
| Drives | How unlabelled drives are named; how SD cards and other filesystems (FAT32, NTFS, ext4) mount; whether anything else is ever mounted under `/media` | [§3.9](03-storage.md#39-removable-drives) |
| Network | Whether `device-name` follows the user-defined device name; how mDNS renames clashing host names | [§5.2](05-network.md#52-host-names) |
| Network | What `az0x-webserver` (TCP 80) serves; what `az01-script-runner` (UDP 8080) does | [§5.3](05-network.md#53-ports) |
| Remote screen | Where its password is set; its wire protocol on TCP 41401 | [§6.4](06-application.md#64-remote-screen) |
| Plugins | Where Plugin SDK plugins are installed, and in what format | [§6.3](06-application.md#63-plugins-and-content) |
| Firmware | Whether 3.10.1 verifies update images against `akai-1.pub`; what the Gen 2 image signature covers; whether Gen 2's boot loader enforces the FIT signatures; what `trusted-verity-digests` covers | [§7.6](07-firmware.md#76-integrity-and-signing) |
| Access | Whether SFTP renames and refused names on exFAT behave as OpenSSH's source says | [§4.8](04-access.md#48-sftp) |
| Access | Whether the host key changes with each firmware release; what the `cert-authority` entry in `/root/.ssh/authorized_keys` is for | [§4.7](04-access.md#47-host-key), [§4.3](04-access.md#43-base-server-configuration) |
| Gen 2 | Everything *(observed)* on Gen 1, checked on a Gen 2 device: processes, ports, the mDNS record, drive mounts | [§2](02-system.md), [§5](05-network.md) |
