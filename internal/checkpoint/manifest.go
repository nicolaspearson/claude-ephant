package checkpoint

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	filesPlaceholder    = "{files}"
	packagesPlaceholder = "{packages}"
)

// Raised on any change to the forms: a manifest stored under another is stale for the hook.
const editForms = 1

var checkKinds = []string{"build", "format", "lint", "other", "test"}

// Hashed even when unnamed or absent, so one added later moves the manifest.
var (
	defaultCIDirectories = []string{".github/workflows"}
	defaultCIFiles       = []string{".gitlab-ci.yml"}
)

type Check struct {
	Command    string   `json:"command"`
	Coverage   bool     `json:"coverage,omitempty"`
	Forced     string   `json:"forced"`
	Kind       string   `json:"kind"`
	Name       string   `json:"name"`
	PerPackage string   `json:"per_package,omitempty"`
	Reads      []string `json:"reads,omitempty"`
	WholeTree  bool     `json:"whole_tree,omitempty"`
}

// EditEntry holds exactly one of File, Fix and Package.
type EditEntry struct {
	File        string   `json:"file,omitempty"`
	Fix         string   `json:"fix,omitempty"`
	Name        string   `json:"name"`
	Package     string   `json:"package,omitempty"`
	RanStatuses []int    `json:"ran,omitempty"`
	Suffixes    []string `json:"suffixes"`
}

type Manifest struct {
	Checks      []Check     `json:"checks"`
	Directories []string    `json:"directories"`
	EditEntries []EditEntry `json:"edit,omitempty"`
	Files       []string    `json:"files"`
	Forms       int         `json:"forms,omitempty"`
	Hashes      []StatePath `json:"hashes"`
	Listings    []StatePath `json:"listings"`
	Stored      time.Time   `json:"stored"`
}

// ReadsAny takes root-relative paths: a `reads` entry ending in `/` takes every path under it, any other is a glob whose `*` crosses `/`. A whole-tree check has no reads, so it takes none.
func (c Check) ReadsAny(paths []string) bool {
	for _, read := range c.Reads {
		for _, changed := range paths {
			if strings.HasSuffix(read, "/") && strings.HasPrefix(changed, read) || MatchGlob(read, changed) {
				return true
			}
		}
	}
	return false
}

// Command fills the form with the paths, each quoted for sh.
func (e EditEntry) Command(paths []string) string {
	quoted := make([]string, 0, len(paths))
	for _, named := range paths {
		quoted = append(quoted, "'"+strings.ReplaceAll(named, "'", `'\''`)+"'")
	}
	joined := strings.Join(quoted, " ")
	if e.Package != "" {
		return strings.ReplaceAll(e.Package, packagesPlaceholder, joined)
	}
	return strings.ReplaceAll(cmp.Or(e.Fix, e.File), filesPlaceholder, joined)
}

func (e EditEntry) Takes(path string) bool {
	return slices.ContainsFunc(e.Suffixes, func(suffix string) bool { return strings.HasSuffix(path, suffix) })
}

func (m Manifest) Describe(w io.Writer) {
	var text bytes.Buffer
	fmt.Fprintf(&text, "CI manifest stored %s: %d checks.\n", m.Stored.Format(time.RFC3339), len(m.Checks))
	for _, check := range m.Checks {
		reads := "reads the whole tree"
		if !check.WholeTree {
			reads = "reads " + strings.Join(check.Reads, ", ")
		}
		if check.Coverage {
			reads += "; a coverage threshold makes it rerun whole"
		}
		fmt.Fprintf(&text, "- %s (%s, %s): %s\n  forced: %s\n", check.Name, check.Kind, reads, check.Command, check.Forced)
		if check.PerPackage != "" {
			fmt.Fprintf(&text, "  per package: %s\n", check.PerPackage)
		}
	}
	if m.Forms == editForms {
		fmt.Fprintf(&text, "Edit hook, forms %d: %d entries.\n", m.Forms, len(m.EditEntries))
		for _, entry := range m.EditEntries {
			form, command := entry.form()
			fmt.Fprintf(&text, "- %s (%s, %s): %s\n", entry.Name, form, strings.Join(entry.Suffixes, " "), command)
			if entry.Fix != "" {
				fmt.Fprintf(&text, "  ran: exit %s\n", joinInts(entry.RanStatuses))
			}
		}
	} else {
		fmt.Fprintf(&text, "Edit hook: not derived with forms %d, so the hook will not use this manifest; --refresh re-derives it.\n", editForms)
	}
	fmt.Fprintf(&text, "Hashed: %s.\n", strings.Join(slices.Concat(m.Files, m.Directories), ", "))
	_, _ = w.Write(text.Bytes())
}

func (m Manifest) HookCurrent() bool {
	return m.Forms == editForms
}

// LoadManifest returns the stored manifest and each CI file or directory whose hash moved since; a missing manifest is fs.ErrNotExist.
func LoadManifest(ctx context.Context, root string) (Manifest, []string, error) {
	manifest, err := readManifest(ctx, root)
	if err != nil {
		return Manifest{}, nil, err
	}
	hashes, listings, err := ciHashes(ctx, root, manifest.Files, manifest.Directories)
	if err != nil {
		return Manifest{}, nil, err
	}
	var moved []string
	for _, pair := range [][2][]StatePath{{manifest.Hashes, hashes}, {manifest.Listings, listings}} {
		for _, now := range pair[1] {
			at := slices.IndexFunc(pair[0], func(stored StatePath) bool { return stored.Path == now.Path })
			if at < 0 || pair[0][at].Hash != now.Hash {
				moved = append(moved, now.Path)
			}
		}
	}
	return manifest, moved, nil
}

// StoreManifest refuses a check list with problems, hashes the named and default CI files and directories, and replaces the root's manifest.
func StoreManifest(ctx context.Context, root string, input io.Reader, now time.Time) (Manifest, error) {
	decoder := json.NewDecoder(input)
	decoder.DisallowUnknownFields()
	var manifest Manifest
	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("the check list is not JSON this command reads: %w", err)
	}
	if problems := manifestProblems(manifest); len(problems) > 0 {
		return Manifest{}, errors.New("check list refused:\n  " + strings.Join(problems, "\n  "))
	}
	manifest.Files = cleanPaths(append(manifest.Files, defaultCIFiles...))
	manifest.Directories = cleanPaths(append(manifest.Directories, defaultCIDirectories...))
	var err error
	if manifest.Hashes, manifest.Listings, err = ciHashes(ctx, root, manifest.Files, manifest.Directories); err != nil {
		return Manifest{}, err
	}
	manifest.Stored = now.UTC().Truncate(time.Second)
	content, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	file, err := manifestFile(ctx, root)
	if err != nil {
		return Manifest{}, err
	}
	// Renamed into place: a reader never sees half a manifest.
	temporary, err := writeTemp(filepath.Dir(file), filepath.Base(file)+".tmp*", append(content, '\n'))
	if err == nil {
		err = os.Rename(temporary, file)
	}
	if err != nil {
		_ = os.Remove(temporary)
		return Manifest{}, err
	}
	return manifest, nil
}

// splits holds where a check runs per package: a coverage threshold reads the whole run's profile, so a per-package run would leave it stale.
func (c Check) splits() bool {
	return c.PerPackage != "" && !c.Coverage
}

func (e EditEntry) form() (string, string) {
	switch {
	case e.Fix != "":
		return "fixes files", e.Fix
	case e.File != "":
		return "checks files", e.File
	default:
		return "checks packages", e.Package
	}
}

func (m Manifest) check(name string) (Check, bool) {
	at := slices.IndexFunc(m.Checks, func(check Check) bool { return check.Name == name })
	if at < 0 {
		return Check{}, false
	}
	return m.Checks[at], true
}

func ciHashes(ctx context.Context, root string, files []string, directories []string) ([]StatePath, []StatePath, error) {
	state, err := PathState(ctx, root, files)
	if err != nil {
		return nil, nil, err
	}
	var listings []StatePath
	for _, directory := range directories {
		entries, readErr := os.ReadDir(filepath.Join(root, filepath.FromSlash(directory)))
		switch {
		case errors.Is(readErr, fs.ErrNotExist):
			listings = append(listings, StatePath{Hash: deleted, Path: directory})
			continue
		case readErr != nil:
			return nil, nil, readErr
		}
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		listings = append(listings, StatePath{Hash: sha1Hex(strings.Join(names, "\n")), Path: directory})
	}
	return state.Paths, listings, nil
}

func cleanPaths(paths []string) []string {
	cleaned := make([]string, 0, len(paths))
	for _, named := range paths {
		cleaned = append(cleaned, path.Clean(filepath.ToSlash(named)))
	}
	slices.Sort(cleaned)
	return slices.Compact(cleaned)
}

func joinInts(values []int) string {
	texts := make([]string, 0, len(values))
	for _, value := range values {
		texts = append(texts, fmt.Sprint(value))
	}
	return strings.Join(texts, ", ")
}

func manifestFile(ctx context.Context, root string) (string, error) {
	file, err := ReviewedFile(ctx, root)
	if err != nil {
		return "", err
	}
	return file + ".ci", nil
}

func manifestProblems(manifest Manifest) []string {
	var problems []string
	seen := map[string]bool{}
	nameProblem := func(name string, label string) {
		switch {
		case name == "":
			problems = append(problems, label+": no name")
		case strings.ContainsAny(name, "=, \t\n"):
			problems = append(problems, label+": a name holds no =, comma or space")
		case seen[name]:
			problems = append(problems, label+": named twice")
		}
		seen[name] = true
	}
	for index, check := range manifest.Checks {
		name := cmp.Or(check.Name, fmt.Sprintf("check %d", index+1))
		nameProblem(check.Name, name)
		if check.Command == "" || check.Forced == "" {
			problems = append(problems, name+": needs a command and its forced form, the same command where no cache applies")
		}
		if !slices.Contains(checkKinds, check.Kind) {
			problems = append(problems, fmt.Sprintf("%s: kind is one of %s", name, strings.Join(checkKinds, ", ")))
		}
		if check.WholeTree == (len(check.Reads) > 0) {
			problems = append(problems, name+": give reads, or whole_tree true, not both")
		}
		if check.PerPackage != "" && !strings.Contains(check.PerPackage, packagesPlaceholder) {
			problems = append(problems, fmt.Sprintf("%s: per_package holds %s where the packages go", name, packagesPlaceholder))
		}
	}
	if manifest.Forms != 0 && manifest.Forms != editForms {
		problems = append(problems, fmt.Sprintf("forms %d is not one this ele stores, which takes forms %d; upgrade ele", manifest.Forms, editForms))
	}
	if len(manifest.EditEntries) > 0 && manifest.Forms != editForms {
		problems = append(problems, fmt.Sprintf("edit entries need forms %d, saying the list was derived with them", editForms))
	}
	for index, entry := range manifest.EditEntries {
		name := cmp.Or(entry.Name, fmt.Sprintf("edit entry %d", index+1))
		nameProblem(entry.Name, name)
		set := 0
		for _, form := range []string{entry.File, entry.Fix, entry.Package} {
			if form != "" {
				set++
			}
		}
		if set != 1 {
			problems = append(problems, name+": give exactly one of fix, file and package")
		}
		if entry.Fix != "" && !strings.Contains(entry.Fix, filesPlaceholder) {
			problems = append(problems, fmt.Sprintf("%s: fix holds %s where the files go", name, filesPlaceholder))
		}
		if entry.File != "" && !strings.Contains(entry.File, filesPlaceholder) {
			problems = append(problems, fmt.Sprintf("%s: file holds %s where the files go", name, filesPlaceholder))
		}
		if entry.Package != "" && !strings.Contains(entry.Package, packagesPlaceholder) {
			problems = append(problems, fmt.Sprintf("%s: package holds %s where the packages go", name, packagesPlaceholder))
		}
		if (entry.Fix != "") != (len(entry.RanStatuses) > 0) {
			problems = append(problems, name+": a fix, and only a fix, gives ran, the exit statuses that mean it ran")
		}
		if len(entry.Suffixes) == 0 || slices.ContainsFunc(entry.Suffixes, func(suffix string) bool { return !strings.HasPrefix(suffix, ".") || len(suffix) < 2 }) {
			problems = append(problems, name+": suffixes lists the file suffixes it takes, each starting with a dot, as .go")
		}
	}
	for _, named := range slices.Concat(manifest.Files, manifest.Directories) {
		if named == "" || filepath.IsAbs(named) || !filepath.IsLocal(filepath.FromSlash(named)) {
			problems = append(problems, fmt.Sprintf("%q: name CI files and directories relative to the root", named))
		}
	}
	if len(manifest.Hashes)+len(manifest.Listings) > 0 || !manifest.Stored.IsZero() {
		problems = append(problems, "hashes, listings and stored are the binary's to write")
	}
	return problems
}

func readManifest(ctx context.Context, root string) (Manifest, error) {
	file, err := manifestFile(ctx, root)
	if err != nil {
		return Manifest{}, err
	}
	content, err := os.ReadFile(file)
	if err != nil {
		return Manifest{}, err
	}
	var manifest Manifest
	if err = json.Unmarshal(content, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("the CI manifest %s does not parse: %w", file, err)
	}
	return manifest, nil
}
