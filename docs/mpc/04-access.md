# 4. Access

SSH is off by default. Turning on the Developer Panel starts it with a **passwordless root login**; SFTP is available over the same login.

**Both generations are the same here**: `/usr/lib/az0x/user-access/` (the scripts, `data-skel` and `etc-overlay`), `/etc/ssh/sshd_config`, `sshd_config.d/10-az0x.conf`, `/root/.profile`, `/etc/profile`, OpenSSH 9.6p1, `/usr/libexec/sftp-server` and the host key are byte-identical in the Gen 1 and Gen 2 images. So the behaviour *(observed)* on Gen 1 is expected on Gen 2.

## 4.1 Enabling

On the device: **Menu → Preferences → Enhancements → Developer Panel**.

The Enhancements page, new in MPC 3.10.1, holds these optional experimental features: MPC Plugin SDK, USB mouse support, screenshot capture, expanded track and plugin limits, advanced audio settings, Developer Panel and Remote Screen ([§6.4](06-application.md#64-remote-screen)).

## 4.2 Logging in

```sh
ssh root@<host name>.local      # e.g. ssh root@mpc-x-se.local
```

Use the mDNS `.local` name or the IP address. A bare host name such as `mpc` may be resolved through the network's DNS search domain to an unrelated address. Host names are shared between devices of a model ([§5.2](05-network.md#52-host-names)).

**Login sequence:**

1. `/root/.profile` (read-only rootfs) sources `/data/root/profile` if present, then runs `/usr/lib/az0x/user-access/disclaimer`, which prints a "CAUTION:" paragraph: modifications are unsupported and may void the warranty; see `/usr/share/doc/inmusic`.
2. `/data/root/profile` (editable) runs `/usr/lib/az0x/user-access/banner`, then `cd /data`. **Sessions start in `/data`.**
3. The banner prints the Akai logo (`/usr/libexec/login-banner-akai`, skipped on a serial terminal), "Welcome to your <pretty name>!" (from `hostnamectl hostname --pretty`), and a warning that SSH has no authentication, pointing to `allow-access.conf` and to `/data/root/profile` for removing the banner.
4. `/etc/profile` (Yocto's) sets `PS1='\u@\h:\w\$ '` (e.g. `root@mpc-x-se:/data# `), `PATH=/usr/local/bin:/usr/bin:/bin` plus `/usr/local/sbin:/usr/sbin:/sbin` for root, and `EDITOR=vi`.

`/usr/share/doc/inmusic/` holds `README.md` (how to configure access, §4.6) and `EULA.txt`.

## 4.3 Base server configuration

The server is OpenSSH 9.6p1 (`/usr/sbin/sshd`, pid file `/run/sshd.pid`). Its unit, `sshd.service`, is **disabled**; the Developer Panel starts it.

`/etc/ssh/sshd_config` (read-only) begins with `Include /etc/ssh/sshd_config.d/*.conf`, then sets:

```
AuthorizedKeysFile .ssh/authorized_keys
KbdInteractiveAuthentication no
Compression no
ClientAliveInterval 15
ClientAliveCountMax 4
Subsystem sftp /usr/libexec/sftp-server
```

`/etc/ssh/sshd_config.d/10-az0x.conf`:

```
HostKey /etc/ssh/ssh_host_ed25519_key
HostKeyAlgorithms ssh-ed25519-cert-v01@openssh.com,ssh-ed25519
PermitRootLogin prohibit-password
PasswordAuthentication no
KbdInteractiveAuthentication no
```

`/root/.ssh/authorized_keys` holds a single `cert-authority` entry, presumably an inMusic certificate authority for support access **(unverified)**.

## 4.4 What the Developer Panel changes

Turning it on runs `/usr/lib/az0x/user-access/enable.sh`:

```sh
cp -an /usr/lib/az0x/user-access/data-skel/* /data/
mount -t overlay overlay -o lowerdir=/usr/lib/az0x/user-access/etc-overlay:/etc /etc
systemctl reload sshd
```

| Source | Adds |
|---|---|
| `data-skel` (copied once, never overwriting) | `/data/ssh/authorized_keys` (empty, mode 600), `/data/ssh/sshd_config.d/allow-access.conf`, `/data/root/profile` |
| `etc-overlay` (mounted over `/etc`: on Gen 1 over its writable overlay, on Gen 2 over the read-only rootfs) | `/etc/ssh/sshd_config.d/00-user.conf`, and an `/etc/shadow` in which root's password is empty |

`00-user.conf` loads the user's configuration before the system's, so it takes precedence:

```
Include /data/ssh/sshd_config.d/*.conf
AuthorizedKeysFile /data/ssh/authorized_keys
```

The default `/data/ssh/sshd_config.d/allow-access.conf`:

```
# To lock down access to SSH keys, delete the content of this file and add
# your key to /data/ssh/authorized_keys
#
# If you want to adjust the configuration, feel free to edit this file; it
# loads before any system configuration and thus takes precedence.

PermitRootLogin yes
PermitEmptyPasswords yes

AuthenticationMethods none

PasswordAuthentication yes
```

**Effective settings** (`sshd -T`) *(observed)*: `permitrootlogin yes`, `permitemptypasswords yes`, `authenticationmethods none`, `passwordauthentication yes`, `pubkeyauthentication yes`, `authorizedkeysfile /data/ssh/authorized_keys`, `allowtcpforwarding yes`, `maxsessions 10`.

With `AuthenticationMethods none`, any client logs in as root without credentials. A client that tries the `none` method first (as OpenSSH and Go's `golang.org/x/crypto/ssh` do) needs no configuration. A server that refuses `none` has had its default login changed.

## 4.5 Disabling

Turning the Developer Panel off runs `/usr/lib/az0x/user-access/disable.sh`: `rm -rf /data/root /data/ssh`, then a reboot. **Any access configuration (§4.6) is lost.**

**Open sessions outlive the listener** *(observed)*. Turning it off stops `sshd`'s listener at once (new connections are refused), but established sessions keep running and answering keepalives. A client cannot rely on its session dropping; to detect the change, it must check that port 22 still accepts connections.

## 4.6 Requiring keys

As documented by inMusic in `/usr/share/doc/inmusic/README.md`:

1. Add public keys to `/data/ssh/authorized_keys` (mode 600).
2. Empty `/data/ssh/sshd_config.d/allow-access.conf`. The base configuration then applies: `PermitRootLogin prohibit-password`, `PasswordAuthentication no`.
3. Run `systemctl reload sshd`.

Both files are on `/data`, so the change survives reboots and updates, on both generations, until the Developer Panel is turned off (§4.5). Other SSH changes must go in `/data/ssh/sshd_config.d/`: `/etc` is read-only on Gen 2, and on Gen 1 its overlay is not meant for user changes.

## 4.7 Host key

| Property | Value |
|---|---|
| Key | `/etc/ssh/ssh_host_ed25519_key`, the only one (`ssh_host_rsa_key` is an empty file) |
| Location | the read-only root filesystem, not `/data` |
| Comment | `az0x-device`; its timestamp matches the firmware build |
| Fingerprint | `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub` |

**The host key is shared and public.** The key pair, private half included, is in the downloadable update image, and the Gen 1 and Gen 2 images of 3.10.1 carry the same one; a running MPC presents it *(observed)*. So:

- every MPC on the same firmware, of either generation, presents the same host key;
- anyone can impersonate an MPC: **the host key authenticates nothing**;
- it presumably changes with each firmware release, so `known_hosts` entries go stale on update **(unverified)**;
- it must not be used to tell devices apart ([§1.3](01-models.md#13-identifiers)).

## 4.8 SFTP

The SFTP subsystem (`/usr/libexec/sftp-server`) runs inside the SSH login, so it needs nothing beyond the Developer Panel. It operates as root, with access to the whole filesystem. `scp` is available too. `rsync` is not ([Annex A](annex-a-userland.md)).

**Renames and errors on exFAT and FAT** (from OpenSSH 9.6p1's `sftp-server.c`; **unverified** on a device):

- **A rename never replaces.** The server renames by making a hard link to the new name, then removing the old one, so a new name that's taken fails.
- **Without hard links,** as on exFAT and FAT ([§3.9](03-storage.md#39-removable-drives)), it falls back to `rename()`, but only after checking that nothing has the new name. These filesystems ignore case, so renaming `kick` to `Kick` fails: `Kick` finds `kick` itself. Renaming through a temporary name works.
- **Errors are coarse.** A name the filesystem refuses (`EINVAL`) is reported as `SSH_FX_BAD_MESSAGE`. Most other errors, a full or read-only filesystem included, are reported as `SSH_FX_FAILURE`, with no reason.
