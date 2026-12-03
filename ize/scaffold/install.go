package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// OriginFile records where an installed template came from. It is not
// copied when the template is rendered.
const OriginFile = ".ize-origin"

var templateNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// Installed is a template written by Install.
type Installed struct {
	Name string
	Dir  string
}

type member struct{ name, dir string }

// Install copies templates from source (a git reference or a local folder)
// into destRoot. A folder with an ize.yaml is one template; otherwise each
// subfolder with an ize.yaml is installed, so one repository can hold a
// pack of templates. name renames a single template. Existing templates
// are replaced only when force is set.
func Install(source, destRoot, name string, force bool, cwd string) ([]Installed, error) {
	var src, origin, defaultName string
	if IsRemote(source) {
		r, err := ParseRemote(source)
		if err != nil {
			return nil, err
		}
		root, err := CacheDir()
		if err != nil {
			return nil, err
		}
		if src, err = Fetch(r, root); err != nil {
			return nil, err
		}
		origin, defaultName = r.String(), r.Name()
	} else {
		src = source
		if !filepath.IsAbs(src) {
			src = filepath.Join(cwd, src)
		}
		info, err := os.Stat(src)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s is not a folder", src)
		}
		origin, defaultName = src, filepath.Base(src)
	}

	members, err := discover(src, name, defaultName)
	if err != nil {
		return nil, err
	}

	// Check every target before writing any, so a pack installs fully or not at all.
	for _, m := range members {
		if !templateNameRe.MatchString(m.name) {
			return nil, fmt.Errorf("%q is not a valid template name: pass --name", m.name)
		}
		if _, err := os.Stat(filepath.Join(destRoot, m.name)); err == nil && !force {
			return nil, fmt.Errorf("template %q already exists in %s: use --force to replace it", m.name, destRoot)
		} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}

	out := make([]Installed, 0, len(members))
	for _, m := range members {
		dst := filepath.Join(destRoot, m.name)
		if err := os.RemoveAll(dst); err != nil {
			return out, err
		}
		if err := copyTree(m.dir, dst); err != nil {
			return out, err
		}
		o := origin
		if m.dir != src {
			o = joinOrigin(origin, filepath.Base(m.dir))
		}
		if err := os.WriteFile(filepath.Join(dst, OriginFile), []byte(o+"\n"), 0o644); err != nil {
			return out, err
		}
		out = append(out, Installed{Name: m.name, Dir: dst})
	}
	return out, nil
}

// joinOrigin adds a pack member's folder to an origin reference.
func joinOrigin(origin, sub string) string {
	if !IsRemote(origin) {
		return filepath.Join(origin, sub)
	}
	r, err := ParseRemote(origin)
	if err != nil {
		return origin
	}
	if r.Subdir == "" {
		r.Subdir = sub
	} else {
		r.Subdir += "/" + sub
	}
	return r.String()
}

func discover(src, name, defaultName string) ([]member, error) {
	if name != "" {
		return []member{{name, src}}, nil
	}
	if _, err := os.Stat(filepath.Join(src, ManifestFile)); err == nil {
		return []member{{defaultName, src}}, nil
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return nil, err
	}
	var pack []member
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		dir := filepath.Join(src, e.Name())
		if _, err := os.Stat(filepath.Join(dir, ManifestFile)); err == nil {
			pack = append(pack, member{e.Name(), dir})
		}
	}
	if len(pack) == 0 {
		return []member{{defaultName, src}}, nil
	}
	return pack, nil
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if rel == OriginFile {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
}
