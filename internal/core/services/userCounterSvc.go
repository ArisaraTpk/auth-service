package services

import (
	"time"

	"simple-gateway/internal/core/ports"

	cron "github.com/robfig/cron/v3"
	"github.com/rs/zerolog"
)

type UserCounterService struct {
	userRepo ports.UserRepo
	logger   zerolog.Logger
	interval time.Duration
	cron     *cron.Cron
}

func NewUserCounterService(userRepo ports.UserRepo, logger zerolog.Logger, interval time.Duration) *UserCounterService {
	c := cron.New()
	return &UserCounterService{
		userRepo: userRepo,
		logger:   logger,
		interval: interval,
		cron:     c,
	}
}

func (s *UserCounterService) Run() {
	go s.logUserCount()

	_, err := s.cron.AddFunc("*/10 * * * *", func() {
		s.logger.Info().Time("Running batch job at", time.Now())
		go s.logUserCount()
	})

	if err != nil {
		s.logger.Error().Err(err).Msg("Error running batch job")
	}

	s.cron.Start()

}

func (s *UserCounterService) Stop() error {
	ctx := s.cron.Stop()
	return ctx.Err()
}

func (s *UserCounterService) logUserCount() {
	count, err := s.userRepo.CountUsers()
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to count users in background task")
		return
	}

	s.logger.Info().Int64("user_count", count).Msg("Current number of users in database")
}
