package files

import (
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
)

// Mounts is where an MPC keeps its files, from its mount table.
type Mounts struct {
	// Storage is the MPC's internal storage, where projects, samples and
	// plugins go, or empty if none is mounted. Where it is depends on the
	// model: /sdcard, /storage or /nvme. The others are empty folders of
	// the root filesystem.
	Storage string
	// StorageReadOnly says Storage is mounted read-only.
	StorageReadOnly bool
	// Factory is the MPC's factory content, such as its instruments'
	// sounds, or empty if the model doesn't mount it.
	Factory string
	// Drives are the drives plugged in, by name.
	Drives []Drive
}

// Drive is a drive plugged into the MPC, such as a USB drive.
type Drive struct {
	// Name is the drive's label, which names the folder it's mounted at.
	Name string
	Path string
	// ReadOnly says it's mounted read-only.
	ReadOnly bool
}

const (
	// mountTable is the MPC's mount table.
	mountTable = "/proc/mounts"
	// factoryContent is where the models that have factory content mount it.
	factoryContent = "/synths"
)

// storages are where the MPC models mount their internal storage.
var storages = []string{"/sdcard", "/storage", "/nvme"}

// ReadMounts returns where the MPC whose files f is keeps its files.
func ReadMounts(f FS) (Mounts, error) {
	r, err := f.Open(mountTable)
	if err != nil {
		return Mounts{}, err
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		return Mounts{}, err
	}
	return parseMounts(string(b)), nil
}

// parseMounts returns where the MPC keeps its files, from table, its mount
// table. Only mount points count, since every model's root filesystem has
// all the folders any model mounts. Drives are what's mounted right under
// /media, but for the MPC's own storage, mounted there again with names that
// start with az01- or acvs-.
func parseMounts(table string) Mounts {
	// readOnly says whether each mount point is mounted read-only; the last
	// mount at a path is the one seen there.
	readOnly := map[string]bool{}
	var m Mounts
	for line := range strings.Lines(table) {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		dir := unescape(fields[1])
		readOnly[dir] = slices.Contains(strings.Split(fields[3], ","), "ro")
		name := path.Base(dir)
		if path.Dir(dir) != "/media" || strings.HasPrefix(name, "az01-") || strings.HasPrefix(name, "acvs-") {
			continue
		}
		if !slices.ContainsFunc(m.Drives, func(d Drive) bool { return d.Path == dir }) {
			m.Drives = append(m.Drives, Drive{Name: name, Path: dir})
		}
	}
	for i, d := range m.Drives {
		m.Drives[i].ReadOnly = readOnly[d.Path]
	}
	slices.SortFunc(m.Drives, func(a, b Drive) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	for _, dir := range storages {
		if ro, ok := readOnly[dir]; ok {
			m.Storage, m.StorageReadOnly = dir, ro
			break
		}
	}
	if _, ok := readOnly[factoryContent]; ok {
		m.Factory = factoryContent
	}
	return m
}

// unescape undoes the mount table's octal escapes, such as \040 for a space.
func unescape(field string) string {
	var b strings.Builder
	for i := 0; i < len(field); i++ {
		if field[i] == '\\' && i+4 <= len(field) {
			if n, err := strconv.ParseUint(field[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		b.WriteByte(field[i])
	}
	return b.String()
}
