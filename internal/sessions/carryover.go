package sessions

import (
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/filelock"
)

// Carryover is an explicitly reported open task attached to a session. Key is
// stable within that session even if its title or next step changes.
type Carryover struct {
	Agent   string    `json:"agent"`
	Session string    `json:"session"`
	Key     string    `json:"key"`
	Title   string    `json:"title"`
	Next    string    `json:"next"`
	Opened  time.Time `json:"opened"`
}

func carryoverPath() string { return filepath.Join(appdir.Config(), "session-carryovers.json") }

func readCarryovers(path string) ([]Carryover, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var tasks []Carryover
	if err := json.Unmarshal(b, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// UpdateCarryover saves or closes one task, preserving its original opening
// time on updates. The GUI reads the file without taking the writer's lock.
func UpdateCarryover(task Carryover, closeTask bool, now time.Time) error {
	path := carryoverPath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	unlock, ok := filelock.Lock(path+".lock", filelock.Wait)
	if !ok {
		return errors.New("could not lock session carryovers")
	}
	defer unlock()
	tasks, err := readCarryovers(path)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(tasks, func(t Carryover) bool {
		return t.Agent == task.Agent && t.Session == task.Session && t.Key == task.Key
	})
	switch {
	case closeTask && i < 0:
		return nil
	case closeTask:
		tasks = slices.Delete(tasks, i, i+1)
	case i >= 0:
		task.Opened = tasks[i].Opened
		tasks[i] = task
	default:
		task.Opened = now
		tasks = append(tasks, task)
	}
	b, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	return edit.WriteAtomic(path, b)
}

// CrossDayCarryovers returns open tasks from before today's local midnight.
func CrossDayCarryovers(now time.Time) ([]Carryover, error) {
	tasks, err := readCarryovers(carryoverPath())
	if err != nil {
		return nil, err
	}
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	tasks = slices.DeleteFunc(tasks, func(task Carryover) bool {
		return !task.Opened.Before(today) || !Reads(task.Agent)
	})
	slices.SortFunc(tasks, func(a, b Carryover) int {
		return cmp.Or(cmp.Compare(a.Agent, b.Agent), a.Opened.Compare(b.Opened),
			cmp.Compare(a.Session, b.Session), cmp.Compare(a.Key, b.Key))
	})
	return tasks, nil
}
