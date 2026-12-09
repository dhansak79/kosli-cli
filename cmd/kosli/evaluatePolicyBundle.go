package main

import (
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// maxPolicyBundleFiles mirrors the ceiling the evaluations API publishes on
// the entries in a policy bundle.
const maxPolicyBundleFiles = 100

// serverPolicyMaxBytes mirrors the cap the evaluations API publishes on a
// policy bundle, which counts the names as well as the sources. It is a fifth
// of what a remote --policy read allows, so a policy can be fetched in full
// and still be too big to send; saying so here beats a rejected request.
const serverPolicyMaxBytes = 1 << 20 // 1 MiB

// policyBundle reads every --path given to evaluate policy, or the one --policy
// of evaluate trail, as the one bundle the API takes, each keyed relative to
// its own root. The caps are checked here so an oversized bundle is named as
// such rather than rejected as an opaque 422, and the byte cap counts the names
// as well as the sources, exactly as the API counts.
func policyBundle(refs []string) (map[string]string, error) {
	roots, err := policyRoots(refs)
	if err != nil {
		return nil, err
	}

	bundle := evaluationPolicyBundle{files: map[string]string{}, rootByName: map[string]string{}}
	for _, root := range roots {
		rootFiles, err := root.bundleFiles()
		if err != nil {
			return nil, err
		}
		if err := bundle.addFiles(root, rootFiles); err != nil {
			return nil, err
		}
	}
	if err := validatePolicyBundleSize(bundle.files); err != nil {
		return nil, err
	}
	return bundle.files, nil
}

type evaluationPolicyBundle struct {
	files      map[string]string
	rootByName map[string]string
}

func (bundle evaluationPolicyBundle) addFiles(root policyRoot, files map[string]string) error {
	for _, name := range slices.Sorted(maps.Keys(files)) {
		first, clash := bundle.rootByName[name]
		if !clash {
			bundle.files[name] = files[name]
			bundle.rootByName[name] = root.ref
			continue
		}
		// Keeping either copy of a file the evaluator loads would decide
		// for the author which policy runs.
		if evaluatorLoads(name) {
			return fmt.Errorf("%s is in both --path %s and --path %s; "+
				"the evaluator would load only one of them", name, first, root.ref)
		}
		logger.Warn("%s from --path %s is not sent, as --path %s already sends one", name, root.ref, first)
	}
	return nil
}

func validatePolicyBundleSize(files map[string]string) error {
	if len(files) > maxPolicyBundleFiles {
		return fmt.Errorf("policy bundle holds %d files, over the limit of %d",
			len(files), maxPolicyBundleFiles)
	}
	size := 0
	for name, source := range files {
		size += len(name) + len(source)
	}
	if size > serverPolicyMaxBytes {
		return fmt.Errorf("policy bundle is %d bytes, over the %d byte limit",
			size, serverPolicyMaxBytes)
	}
	return nil
}

// policyRoots drops a --path that names a root already given, however it is
// spelled, and refuses one inside another: each file below the inner root would
// travel under two names, and the evaluator would read both as modules.
func policyRoots(refs []string) ([]policyRoot, error) {
	var roots []policyRoot
	var locals []policyRoot
	for _, ref := range refs {
		if isRemotePolicyRef(ref) {
			roots = append(roots, policyRoot{ref: ref})
			continue
		}
		absolute, err := filepath.Abs(ref)
		if err != nil {
			return nil, err
		}
		root := policyRoot{ref: ref, absolute: absolute}
		repeated, err := root.compare(locals)
		if err != nil {
			return nil, err
		}
		if !repeated {
			roots = append(roots, root)
			locals = append(locals, root)
		}
	}
	return roots, nil
}

type policyRoot struct {
	ref      string
	absolute string
}

func (root policyRoot) compare(previous []policyRoot) (bool, error) {
	for _, other := range previous {
		switch {
		case root.absolute == other.absolute:
			return true, nil
		case root.isWithin(other):
			return false, fmt.Errorf("--path %s is inside --path %s, so its files would be sent twice", root.ref, other.ref)
		case other.isWithin(root):
			return false, fmt.Errorf("--path %s is inside --path %s, so its files would be sent twice", other.ref, root.ref)
		}
	}
	return false, nil
}

func (root policyRoot) isWithin(other policyRoot) bool {
	rel, err := filepath.Rel(other.absolute, root.absolute)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// evaluatorLoads mirrors the rule the evaluator reads a bundle by: modules
// other than tests, and data files. Every other entry travels unread.
func evaluatorLoads(name string) bool {
	switch path.Base(name) {
	case "data.json", "data.yaml", "data.yml":
		return true
	}
	if strings.HasSuffix(name, ".ergo.yaml") || strings.HasSuffix(name, ".ergo.yml") {
		return true
	}
	return strings.HasSuffix(name, ".rego") && !strings.HasSuffix(name, "_test.rego")
}

func (root policyRoot) bundleFiles() (map[string]string, error) {
	if !isRemotePolicyRef(root.ref) {
		if info, err := os.Stat(root.ref); err == nil && info.IsDir() {
			return root.directoryFiles()
		}
	}

	source, err := loadPolicy(root.ref)
	if err != nil {
		return nil, err
	}
	return map[string]string{root.bundleKey(): string(source)}, nil
}

// directoryFiles collects every file below root outside a dot-directory,
// keyed by its path relative to it. Files the evaluator does not load still
// travel, so a policy's notes stay with it. Reads go through an os.Root, so a
// link is followed only to a file inside root: the directory may come from a
// checkout its sender did not write, and what leaves this machine must be what
// they pointed at.
func (root policyRoot) directoryFiles() (map[string]string, error) {
	confined, err := os.OpenRoot(root.ref)
	if err != nil {
		return nil, fmt.Errorf("failed to read policy directory: %w", err)
	}
	defer func() { _ = confined.Close() }()

	directory := policyDirectoryFiles{root: root.ref, confined: confined, files: map[string]string{}}
	if err := fs.WalkDir(confined.FS(), ".", directory.collect); err != nil {
		return nil, err
	}
	if len(directory.files) == 0 {
		// The API takes at least one file, so an empty directory is named here
		// rather than sent to be refused.
		return nil, fmt.Errorf("no file found under %s", root.ref)
	}
	return directory.files, nil
}

type policyDirectoryFiles struct {
	root     string
	confined *os.Root
	files    map[string]string
}

func (directory policyDirectoryFiles) collect(name string, entry fs.DirEntry, walkErr error) error {
	if walkErr != nil {
		return walkErr
	}
	if entry.IsDir() {
		// .git and .github belong to the repository a policy is kept in,
		// not to the policy.
		if name != "." && strings.HasPrefix(entry.Name(), ".") {
			return fs.SkipDir
		}
		return nil
	}
	source, err := policyDirectoryFile(directory.confined, directory.root, name, entry)
	if err != nil {
		return err
	}
	// fs.WalkDir names are slash-separated on every platform, which is how
	// relative paths reach the API.
	directory.files[name] = source
	return nil
}

// bundleKey names the policy inside the uploaded bundle. Only the base
// name travels: the server refuses a path that is absolute or that climbs out
// of the bundle, and where the file sits on this machine is not its business.
// The name is kept as given rather than forced to .rego: the evaluator loads a
// file by its name, as evaluatorLoads does, so a file it would not load, such as
// a README, still travels as one.
func (root policyRoot) bundleKey() string {
	base := filepath.Base(root.ref)
	if isRemotePolicyRef(root.ref) {
		if parsed, err := url.Parse(root.ref); err == nil {
			base = path.Base(parsed.Path)
		}
	}
	switch base {
	case ".", "..", "/", "":
		return "policy.rego"
	}
	return base
}
