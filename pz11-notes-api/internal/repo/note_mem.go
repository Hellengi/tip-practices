package repo

import (
	"cmp"
	"slices"
	"strings"
	"sync"

	"example.com/notes-api/internal/core"
)

type NoteRepoMem struct {
	mu    sync.RWMutex
	notes map[int64]core.Note
	next  int64
}

func NewNoteRepoMem() *NoteRepoMem {
	return &NoteRepoMem{notes: make(map[int64]core.Note)}
}

func (r *NoteRepoMem) Create(n core.Note) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	n.ID = r.next
	r.notes[n.ID] = n
	return n, nil
}

func (r *NoteRepoMem) Get(id int64) (core.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.notes[id]
	if !ok {
		return core.Note{}, core.ErrNotFound
	}
	return n, nil
}

func (r *NoteRepoMem) List(q string, limit, offset int) ([]core.Note, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	found := make([]core.Note, 0, len(r.notes))
	for _, n := range r.notes {
		if strings.Contains(strings.ToLower(n.Title), strings.ToLower(q)) {
			found = append(found, n)
		}
	}
	slices.SortFunc(found, func(a, b core.Note) int { return cmp.Compare(a.ID, b.ID) })
	from := min(offset, len(found))
	to := min(from+limit, len(found))
	return found[from:to], len(found), nil
}

func (r *NoteRepoMem) Update(id int64, change func(*core.Note)) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.notes[id]
	if !ok {
		return core.Note{}, core.ErrNotFound
	}
	change(&n)
	r.notes[id] = n
	return n, nil
}

func (r *NoteRepoMem) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[id]; !ok {
		return core.ErrNotFound
	}
	delete(r.notes, id)
	return nil
}
