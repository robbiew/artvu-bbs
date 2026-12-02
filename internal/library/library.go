package library

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/robbiew/artvu-bbs/internal/art"
)

var extensions = map[string]bool{".ans": true, ".ansi": true, ".asc": true, ".txt": true, ".nfo": true, ".diz": true, ".mem": true, ".lit": true, ".ice": true}

type Entry struct {
	Name, Path string
	Dir        bool
	Sauce      art.Sauce
}
type Library struct{ Root string }

func Open(root string) (*Library, error) {
	p, e := filepath.Abs(root)
	if e != nil {
		return nil, e
	}
	p, e = filepath.EvalSymlinks(p)
	if e != nil {
		return nil, e
	}
	return &Library{p}, nil
}
func (l *Library) resolve(path string) (string, error) {
	p, e := filepath.EvalSymlinks(path)
	if e != nil {
		return "", e
	}
	rel, e := filepath.Rel(l.Root, p)
	if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path outside library")
	}
	return p, nil
}
func (l *Library) List(path, filter string) ([]Entry, error) {
	p, e := l.resolve(path)
	if e != nil {
		return nil, e
	}
	entries, e := os.ReadDir(p)
	if e != nil {
		return nil, e
	}
	out := []Entry{}
	for _, v := range entries {
		if strings.HasPrefix(v.Name(), ".") || v.Type()&os.ModeSymlink != 0 {
			continue
		}
		if !v.IsDir() && !extensions[strings.ToLower(filepath.Ext(v.Name()))] {
			continue
		}
		item := Entry{Name: v.Name(), Path: filepath.Join(p, v.Name()), Dir: v.IsDir()}
		if !item.Dir {
			info, err := v.Info()
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			item.Sauce = readSauce(item.Path)
		}
		hay := item.Name + " " + item.Sauce.Title + " " + item.Sauce.Author + " " + item.Sauce.Group
		if !strings.Contains(strings.ToLower(hay), strings.ToLower(filter)) {
			continue
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Dir != out[j].Dir {
			return out[i].Dir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}
func readSauce(path string) art.Sauce {
	f, e := os.Open(path)
	if e != nil {
		return art.Sauce{}
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || info.Size() < 128 {
		return art.Sauce{}
	}
	var b [128]byte
	if _, e = f.ReadAt(b[:], info.Size()-128); e != nil {
		return art.Sauce{}
	}
	s, _ := art.ParseSauce(b[:])
	return s
}
func (l *Library) Read(path string) ([]byte, error) {
	p, e := l.resolve(path)
	if e != nil {
		return nil, e
	}
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file")
	}
	b, e := io.ReadAll(io.LimitReader(f, art.MaxFileSize+1))
	if e != nil {
		return nil, e
	}
	if len(b) > art.MaxFileSize {
		return nil, fmt.Errorf("file exceeds 8 MiB")
	}
	return b, nil
}

// Summary describes a directory without loading the artwork bodies. Files counts
// only formats the viewer supports; hidden staging paths and symlinks are ignored.
type Summary struct {
	Directories, Files int
	Groups             []string
}

func (l *Library) Summary(path string) (Summary, error) {
	p, err := l.resolve(path)
	if err != nil {
		return Summary{}, err
	}
	var result Summary
	err = filepath.WalkDir(p, func(name string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if name == p {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			if filepath.Dir(name) == p {
				result.Directories++
			}
			return nil
		}
		if extensions[strings.ToLower(filepath.Ext(name))] {
			info, e := d.Info()
			if e != nil {
				return e
			}
			if info.Mode().IsRegular() {
				result.Files++
			}
		}
		return nil
	})
	if err != nil {
		return result, err
	}
	// fetch16c's manifest is the authoritative pack group, when available.
	f, e := os.Open(filepath.Join(p, ".fetch16c.json"))
	if e == nil {
		defer f.Close()
		var m struct {
			Groups []string `json:"groups"`
		}
		if json.NewDecoder(io.LimitReader(f, 65536)).Decode(&m) == nil {
			result.Groups = m.Groups
		}
	}
	return result, nil
}

// DirectoryCount counts visible immediate child folders without traversing packs.
func (l *Library) DirectoryCount(path string) (int, error) {
	p, e := l.resolve(path)
	if e != nil {
		return 0, e
	}
	entries, e := os.ReadDir(p)
	if e != nil {
		return 0, e
	}
	n := 0
	for _, v := range entries {
		if v.IsDir() && !strings.HasPrefix(v.Name(), ".") {
			n++
		}
	}
	return n, nil
}
