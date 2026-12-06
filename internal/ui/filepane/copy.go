package filepane

import (
	"context"
	"strings"

	"fyne.io/fyne/v2/lang"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/ui/activity"
)

// job is a copy waiting or under way, of one or more items.
type job struct {
	from  files.FS
	paths []string
	to    *Pane
	dir   string
}

// what says what the job copies: the item's name, or how many items.
func (j job) what() string {
	if len(j.paths) == 1 {
		return j.from.Base(j.paths[0])
	}
	return lang.L("{{.Count}} items", map[string]any{"Count": len(j.paths)})
}

// Copier copies items to panes, one copy at a time. Each shows as a task in
// the app's activity: once it has gone on for a moment, or once it failed.
// It's only used on the UI goroutine.
type Copier struct {
	activity *activity.Source
	waiting  []job
	// cancel stops the copy under way, or is nil, and task shows it.
	cancel context.CancelFunc
	task   *activity.Task
	// sizes says how much the copy under way has copied.
	sizes string
}

// NewCopier returns a copier that reports its copies to source.
func NewCopier(source *activity.Source) *Copier {
	return &Copier{activity: source}
}

// Drop copies the items at paths in from, dropped on to, to dir, a folder it
// shows or one in it, or says why it can't if it's read-only.
func (c *Copier) Drop(from files.FS, paths []string, to *Pane, dir string) {
	if r := to.ReadOnlyAt(dir); r != nil {
		to.ShowStatus(lang.L("Can't copy to {{.Place}}: it's read-only.", map[string]any{"Place": r.Name}))
		return
	}
	c.Copy(from, paths, to, dir)
}

// Copy copies the items at paths in from to dir, a folder of to's files, as
// one copy. If something there has the name of one of them, it asks whether
// to replace them first, once. Once done, to lists dir again, if it shows it,
// with the items copied selected.
func (c *Copier) Copy(from files.FS, paths []string, to *Pane, dir string) {
	if !to.WritableAt(dir) {
		return
	}
	j := job{from: from, paths: paths, to: to, dir: dir}
	go func() {
		clashes := clashing(from, paths, to.fs, j.dir)
		to.do(func() {
			if len(clashes) == 0 {
				// Nothing has their names, or the copy says why it can't.
				c.add(j)
				return
			}
			title, message := replaceQuestion(clashes)
			askConfirm(windowOf(to), title, message, lang.L("Replace"), func() { c.add(j) })
		})
	}()
}

// Busy says whether a copy is under way or waiting.
func (c *Copier) Busy() bool {
	return c.cancel != nil || len(c.waiting) > 0
}

// add copies j once the copies before it are done.
func (c *Copier) add(j job) {
	c.waiting = append(c.waiting, j)
	if c.cancel == nil {
		c.next()
	} else {
		c.showDetail()
	}
}

// next starts the next copy waiting, if there's one.
func (c *Copier) next() {
	if len(c.waiting) == 0 {
		return
	}
	j := c.waiting[0]
	c.waiting = c.waiting[1:]
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.task = c.activity.Start(lang.L("Copying {{.Name}} to {{.Place}}", map[string]any{"Name": j.what(), "Place": j.to.where}), c.stop)
	c.sizes = lang.L("Counting files…")
	c.showDetail()
	go func() {
		err := files.Copy(ctx, j.from, j.paths, j.to.fs, j.dir, func(p files.Progress) {
			j.to.do(func() { c.progress(p) })
		})
		j.to.do(func() { c.done(j, err) })
	}()
}

// progress shows how far the copy under way has got.
func (c *Copier) progress(p files.Progress) {
	if p.Counting {
		c.sizes = lang.L("Counting files: {{.Count}} so far", map[string]any{"Count": p.Files})
		c.showDetail()
		return
	}
	value := c.task.Value()
	switch {
	case p.Bytes > 0:
		value = float64(p.BytesDone) / float64(p.Bytes)
	case p.Files > 0:
		value = float64(p.FilesDone) / float64(p.Files)
	}
	sizes := lang.L("{{.Done}} of {{.Total}}", map[string]any{"Done": formatSize(p.BytesDone), "Total": formatSize(p.Bytes)})
	if p.Files > 1 {
		sizes = lang.L("{{.Done}} of {{.Total}} files, {{.Sizes}}", map[string]any{"Done": p.FilesDone, "Total": p.Files, "Sizes": sizes})
	}
	c.sizes = sizes
	c.task.Set(value, c.detail())
}

// showDetail says how much the copy under way has copied, and how many
// copies are waiting.
func (c *Copier) showDetail() {
	c.task.Set(c.task.Value(), c.detail())
}

// detail returns how much the copy under way has copied, and how many copies
// are waiting.
func (c *Copier) detail() string {
	text := c.sizes
	if n := len(c.waiting); n > 0 {
		more := lang.L("{{.Count}} more waiting", map[string]any{"Count": n})
		if text == "" {
			text = more
		} else {
			text += " · " + more
		}
	}
	return text
}

// done ends job j, which ended with err, and starts the next.
func (c *Copier) done(j job, err error) {
	c.cancel()
	c.cancel = nil
	switch {
	case err == nil:
		c.task.Done("")
	case files.ProblemOf(err) == files.Cancelled:
		c.task.Cancelled()
	default:
		c.task.Fail(describe(lang.L("Couldn't copy {{.Name}} to {{.Place}}.", map[string]any{"Name": j.what(), "Place": j.to.where}), err))
	}
	// Even a failed copy may have copied something.
	if j.to.dir == j.dir {
		names := make([]string, len(j.paths))
		for i, path := range j.paths {
			names[i] = j.from.Base(path)
		}
		j.to.Load(j.dir, names...)
	}
	c.next()
}

// stop cancels the copy under way and those waiting.
func (c *Copier) stop() {
	c.waiting = nil
	if c.cancel != nil {
		c.cancel()
	}
}

// clashing returns the items in dir, in dst, with the names of the items at
// paths, in src, in their order. It lists dir once for several items, since
// on the MPC each look is a round trip. If it can't look, it returns none:
// the copy then says why it can't copy.
func clashing(src files.FS, paths []string, dst files.FS, dir string) []files.Entry {
	if len(paths) == 1 {
		if e, err := dst.Stat(dst.Join(dir, src.Base(paths[0]))); err == nil {
			return []files.Entry{e}
		}
		return nil
	}
	entries, err := dst.ReadDir(dir)
	if err != nil {
		return nil
	}
	there := make(map[string]files.Entry, len(entries))
	for _, e := range entries {
		there[e.Name] = e
	}
	var clashes []files.Entry
	for _, p := range paths {
		if e, ok := there[src.Base(p)]; ok {
			clashes = append(clashes, e)
		}
	}
	return clashes
}

// mostNamed is how many names a question lists at most.
const mostNamed = 5

// nameList lists names for a question: the first mostNamed, then how many
// more.
func nameList(names []string) string {
	if len(names) <= mostNamed {
		return strings.Join(names, ", ")
	}
	return lang.L("{{.Names}} and {{.Count}} more", map[string]any{"Names": strings.Join(names[:mostNamed], ", "), "Count": len(names) - mostNamed})
}

// replaceQuestion asks whether to replace clashes, the items with the names
// of those copied: its title, and its message.
func replaceQuestion(clashes []files.Entry) (title, message string) {
	if len(clashes) == 1 {
		name := clashes[0].Name
		if clashes[0].Dir() {
			return lang.L("Replace folder?"), lang.L("There's already a folder named {{.Name}} there. Files in it with the same names as the ones copied will be replaced.", map[string]any{"Name": name})
		}
		return lang.L("Replace file?"), lang.L("There's already a file named {{.Name}} there. It will be replaced.", map[string]any{"Name": name})
	}
	names := make([]string, len(clashes))
	folders := false
	for i, e := range clashes {
		folders = folders || e.Dir()
		names[i] = e.Name
	}
	list := nameList(names)
	if !folders {
		return lang.L("Replace files?"), lang.L("These files are already there: {{.Names}}. They will be replaced.", map[string]any{"Names": list})
	}
	return lang.L("Replace items?"), lang.L("These are already there: {{.Names}}. Files will be replaced. Folders will be merged: files in them with the same names as the ones copied will be replaced.", map[string]any{"Names": list})
}
