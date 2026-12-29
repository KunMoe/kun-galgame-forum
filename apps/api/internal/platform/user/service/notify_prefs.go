package service

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
)

func (s *UserService) MutedNotificationTypes(ctx context.Context, userID int) ([]string, error) {
	state, err := s.stateRepo.FindByID(ctx, userID)
	if database.NoRows(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	if state.MutedNotificationTypes == nil {
		return []string{}, nil
	}
	return state.MutedNotificationTypes, nil
}

func (s *UserService) ReplaceMutedNotificationTypes(ctx context.Context, userID int, dbKeys []string) error {
	if err := s.stateRepo.Ensure(ctx, userID); err != nil {
		return err
	}
	return s.stateRepo.UpdateMutedTypes(ctx, userID, dbKeys)
}

func (s *UserService) SetMutedNotificationType(ctx context.Context, userID int, dbKey string, muted bool) ([]string, error) {
	if err := s.stateRepo.Ensure(ctx, userID); err != nil {
		return nil, err
	}
	return s.stateRepo.SetMutedType(ctx, userID, dbKey, muted)
}
