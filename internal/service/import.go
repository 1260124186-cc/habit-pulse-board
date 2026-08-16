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
		if err := s.importDay(ctx, day); err != nil {
			return err
		}
	}
	return nil
}

func (s *RoutineImportService) importDay(ctx context.Context, day string) error {
	document, err := s.source.Open(ctx, day)
	if err != nil {
		return err
	}
	defer document.Close()

	for _, checkIn := range document.CheckIns() {
		if err := s.repository.RecordCheckIn(ctx, checkIn); err != nil {
			return err
		}
	}
	return nil
}
