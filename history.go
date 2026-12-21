package main

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type entry struct {
	ID                     string
	Action, Source, Result string
	Favorite               bool
}

func (e entry) matches(search, filter string, star bool) bool {
	return (!star || e.Favorite) && (filter == "" || filter == e.Action) && strings.Contains(strings.ToLower(e.Source+"\n"+e.Result), strings.ToLower(search))
}

type history struct {
	dir     string
	entries []entry
}

func (h *history) load() error {
	b, err := os.ReadFile(filepath.Join(h.dir, "history.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var data []entry
	if err = json.Unmarshal(b, &data); err == nil {
		for i := range data {
			if data[i].ID == "" {
				data[i].ID = rand.Text()
			}
		}
		h.entries = data
	}
	return err
}

func (h *history) add(action, src, result string) {
	h.entries = append([]entry{{ID: rand.Text(), Action: action, Source: src, Result: result}}, h.entries...)
}

func (h history) save() error {
	b, err := json.Marshal(h.entries)
	if err != nil {
		return err
	}
	return atomicWrite(h.dir, "history.json", b)
}

func atomicWrite(dir, name string, b []byte) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}

var cacheLock sync.Mutex

func readClip(dir, key string) []byte {
	if dir == "" {
		return nil
	}
	data, _ := os.ReadFile(filepath.Join(dir, key+".mp3"))
	return data
}

func saveClip(dir, key string, data []byte, limit int64) {
	if dir == "" || int64(len(data)) > limit {
		return
	}
	cacheLock.Lock()
	defer cacheLock.Unlock()
	if atomicWrite(dir, key+".mp3", data) != nil {
		return
	}
	files, _ := os.ReadDir(dir)
	var total int64
	var items []os.FileInfo
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".mp3") {
			continue
		}
		if info, err := f.Info(); err == nil {
			items = append(items, info)
			total += info.Size()
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ModTime().Before(items[j].ModTime()) })
	for _, info := range items {
		if total <= limit {
			break
		}
		if os.Remove(filepath.Join(dir, info.Name())) == nil {
			total -= info.Size()
		}
	}
}
