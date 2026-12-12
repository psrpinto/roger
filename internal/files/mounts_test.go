package files

import (
	"reflect"
	"testing"
)

// The mount tables below follow each model's mount units in the MPC's update
// images. Only the mount points and the read-only option matter; the sources
// and filesystem types are illustrative.

// gen1System is what every Gen 1 MPC mounts, whatever its storage.
const gen1System = `/dev/root / ext4 ro,relatime 0 0
proc /proc proc rw,nosuid,nodev,noexec,relatime 0 0
/dev/mmcblk0p8 /data ext4 rw,relatime 0 0
overlay /etc overlay rw,relatime,lowerdir=/etc,upperdir=/data/system/etc/overlay 0 0
overlay /var overlay rw,relatime,lowerdir=/var,upperdir=/data/system/var/overlay 0 0
tmpfs /media tmpfs rw,nosuid,nodev,mode=1777 0 0
tmpfs /tmp tmpfs rw,nosuid,nodev 0 0
/dev/mmcblk0p8 /media/az01-internal ext4 rw,relatime 0 0
`

// gen2System is what every Gen 2 MPC mounts, whatever its storage.
const gen2System = `/dev/dm-0 / ext4 ro,relatime 0 0
proc /proc proc rw,nosuid,nodev,noexec,relatime 0 0
/dev/mmcblk0p9 /data ext4 rw,relatime 0 0
/dev/mmcblk0p9 /var/lib ext4 rw,relatime 0 0
/dev/mmcblk0p10 /factory ext4 rw,relatime 0 0
tmpfs /media tmpfs rw,nosuid,nodev,mode=1777 0 0
tmpfs /tmp tmpfs rw,nosuid,nodev 0 0
`

// drives are a USB drive whose label has a space, mounted the way the MPC
// mounts drives, and an SD card mounted read-only, as a locked one is.
const drives = `/dev/sda1 /media/my\040samples exfat rw,nosuid,nodev,noexec,relatime,nosymfollow,fmask=0022,dmask=0022,iocharset=utf8,errors=remount-ro 0 0
/dev/sdb1 /media/BACKUP vfat ro,nosuid,nodev,noexec 0 0
/dev/sdb1 /media/BACKUP vfat ro,nosuid,nodev,noexec 0 0
/dev/sdc1 /media/BACKUP/nested vfat rw 0 0
`

// wantDrives are the drives in drives.
var wantDrives = []Drive{{Name: "BACKUP", Path: "/media/BACKUP", ReadOnly: true}, {Name: "my samples", Path: "/media/my samples"}}

func TestParseMounts(t *testing.T) {
	for _, tc := range []struct {
		models string
		table  string
		want   Mounts
	}{
		{
			// The internal SD card, and /media/acvs-content binding the
			// root filesystem's empty /storage.
			models: "X, Live, Live II",
			table: gen1System + `/dev/mmcblk1p1 /sdcard ext4 rw,relatime 0 0
/dev/mmcblk1p1 /media/az01-internal-sd ext4 rw,relatime 0 0
/dev/root /media/acvs-content ext4 ro,relatime 0 0
`,
			want: Mounts{Storage: "/sdcard"},
		},
		{
			models: "X SE, Key 61",
			table: gen1System + `/dev/mmcblk1p1 /sdcard ext4 rw,relatime 0 0
/dev/mmcblk1p1 /media/az01-internal-sd ext4 rw,relatime 0 0
/dev/mmcblk0p7 /synths ext4 ro,relatime 0 0
/dev/mmcblk0p7 /media/acvs-synths ext4 ro,relatime 0 0
/dev/root /media/acvs-content ext4 ro,relatime 0 0
`,
			want: Mounts{Storage: "/sdcard", Factory: "/synths"},
		},
		{
			// /sdcard is the root filesystem's empty folder.
			models: "One, Key 37",
			table: gen1System + `/dev/mmcblk0p9 /storage ext4 rw,relatime 0 0
/dev/mmcblk0p9 /media/acvs-content ext4 rw,relatime 0 0
`,
			want: Mounts{Storage: "/storage"},
		},
		{
			// /storage overlays the read-only eMMC partition with an image
			// file on /data.
			models: "One+",
			table: gen1System + `/dev/mmcblk0p9 /storage-lower ext4 ro,relatime 0 0
/dev/loop0 /data/system/acvs-content ext4 rw,relatime 0 0
overlay /storage overlay rw,relatime,lowerdir=/storage-lower,upperdir=/data/system/acvs-content/upper 0 0
overlay /media/acvs-content overlay rw,relatime 0 0
`,
			want: Mounts{Storage: "/storage"},
		},
		{
			// /storage is an exFAT partition in an image file on /data.
			models: "One (Gen 2), Key 37 (Gen 2), Force (Gen 2)",
			table: gen2System + `/dev/loop0p1 /storage exfat rw,relatime,fmask=0022,dmask=0022,iocharset=utf8,errors=remount-ro 0 0
/dev/mmcblk0p11 /synths ext4 ro,relatime 0 0
`,
			want: Mounts{Storage: "/storage", Factory: "/synths"},
		},
		{
			models: "XL, Live III",
			table: gen2System + `/dev/nvme0n1p2 /nvme ext4 rw,relatime 0 0
/dev/nvme0n1p1 /synths ext4 ro,relatime 0 0
`,
			want: Mounts{Storage: "/nvme", Factory: "/synths"},
		},
		{
			models: "none: no storage mounted, such as a test server",
			table:  gen2System,
			want:   Mounts{},
		},
		{
			models: "any, with storage mounted read-only",
			table:  gen1System + "/dev/mmcblk1p1 /sdcard ext4 ro,relatime 0 0\n",
			want:   Mounts{Storage: "/sdcard", StorageReadOnly: true},
		},
	} {
		t.Run(tc.models, func(t *testing.T) {
			got := parseMounts(tc.table + drives)
			tc.want.Drives = wantDrives
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("parseMounts = %+v, want %+v", got, tc.want)
			}
		})
	}
}
