package service

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"

	"kun-galgame-api/internal/infrastructure/sitetime"
	"kun-galgame-api/internal/platform/moemoepoint"
)

var (
	ErrAlreadyCheckedIn = errors.New("already checked in today")
	ErrUpstream         = errors.New("account service unavailable")
	ErrNotFound         = errors.New("user not found")
)

type CheckInResult struct {
	Date    string
	Awarded int
	Balance int
}

func (s *UserService) CheckIn(ctx context.Context, userID int) (CheckInResult, error) {
	// Check-in date is the Asia/Shanghai calendar day; UTC keys missed ~20% of daily check-ins.
	date := s.now().In(sitetime.Location()).Format("2006-01-02")
	key := moemoepoint.Key("daily_checkin", fmt.Sprintf("%d_%s", userID, date))
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	delta := int(h.Sum32() % uint32(moemoepoint.CheckinMaxReward+1))

	if err := s.stateRepo.Ensure(ctx, userID); err != nil {
		return CheckInResult{}, err
	}
	applied, err := s.stateRepo.CheckIn(ctx, userID)
	if err != nil {
		return CheckInResult{}, err
	}
	if !applied {
		return CheckInResult{}, ErrAlreadyCheckedIn
	}

	if delta != 0 {
		if err := moemoepoint.AwardSync(userID, delta, moemoepoint.ReasonDailyCheckin, "", key); err != nil {
			if rerr := s.stateRepo.ResetDailyCheckIn(ctx, userID); rerr != nil {
				slog.Error("check-in gate restore failed", "user_id", userID, "err", rerr)
			}
			return CheckInResult{}, fmt.Errorf("%w: %w", ErrUpstream, err)
		}
	}

	state, err := s.stateRepo.FindByID(ctx, userID)
	if err != nil {
		return CheckInResult{}, err
	}
	return CheckInResult{Date: date, Awarded: delta, Balance: state.Moemoepoint}, nil
}
