package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/mghdotco/crawlforge/internal/model"
)

// Store provides thread-safe audit history storage with optional JSON disk persistence.
type Store struct {
	mu      sync.RWMutex
	dir     string
	reports map[string]*model.SiteReport
}

// New initializes a Store. If dir is non-empty, existing *.json reports are loaded from it.
func New(dir string) (*Store, error) {
	s := &Store{
		dir:     dir,
		reports: map[string]*model.SiteReport{},
	}
	if dir == "" {
		return s, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var rep model.SiteReport
		if err := json.Unmarshal(raw, &rep); err == nil && rep.ID != "" {
			s.reports[rep.ID] = &rep
		}
	}
	return s, nil
}

// Save stores a report in memory and writes it to disk when configured.
func (s *Store) Save(rep *model.SiteReport) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reports[rep.ID] = rep
	if s.dir == "" {
		return nil
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.dir, filepath.Base(rep.ID)+".json"), data, 0o644)
}

// Get retrieves a report by ID.
func (s *Store) Get(id string) (*model.SiteReport, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rep, ok := s.reports[id]
	return rep, ok
}

// List returns reports sorted newest-first.
func (s *Store) List() []*model.SiteReport {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.SiteReport, 0, len(s.reports))
	for _, rep := range s.reports {
		list = append(list, rep)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].StartedAt.After(list[j].StartedAt)
	})
	return list
}
