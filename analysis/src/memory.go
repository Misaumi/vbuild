package main

import (
	"sync"

	"analysis/include"
)

type MemReportRepo struct {
	mu    sync.Mutex
	items []domain.Report
}

func (r *MemReportRepo) Save(rep domain.Report) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, rep)
}

func (r *MemReportRepo) Get(id string) (domain.Report, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.items {
		if x.ID == id {
			return x, nil
		}
	}
	return domain.Report{}, domain.ErrReportNotFound
}

func (r *MemReportRepo) ListByAssignment(assignment string) []domain.Report {
	r.mu.Lock()
	defer r.mu.Unlock()
	res := []domain.Report{}
	for _, x := range r.items {
		if x.Assignment == assignment {
			res = append(res, x)
		}
	}
	return res
}
