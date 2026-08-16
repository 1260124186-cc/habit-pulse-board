package service

import (
	"context"

	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

type RoutineImportService struct {
	repository store.Repository
	source     store.RoutineSource
}

func NewRoutineImportService(repository store.Repository, source store.RoutineSource) *RoutineImportService {
	return &RoutineImportService{repository: repository, source: source}
}

func (s *RoutineImportService) ImportDays(ctx context.Context, days []string) error {
	for _, day := range days {
		document, err := s.source.Open(ctx, day)
		if err != nil {
			return err
		}
		for _, checkIn := range document.CheckIns() {
			if err := s.repository.RecordCheckIn(ctx, checkIn); err != nil {
				_ = document.Close()
				return err
			}
		}
		if err := document.Close(); err != nil {
			return err
		}
	}
	return nil
}
