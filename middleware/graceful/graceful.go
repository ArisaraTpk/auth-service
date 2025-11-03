package graceful

import (
	"fmt"

	"github.com/rs/zerolog/log"
)

type GracefulShutdown func() error

type Shutdown struct {
	list []GracefulShutdown
}

func (s *Shutdown) BindShutdown(f GracefulShutdown) {
	s.list = append(s.list, f)
}

func (s *Shutdown) CloseAll() {
	l := log.Logger
	l.Info().Msg("Start GracefulShutdown...")
	for i, f := range s.list {
		l.Info().Msg("Start GracefulShutdown")
		err := f()
		if err != nil {
			l.Error().Err(err).Msg(fmt.Sprintf("Close function error"))
		}
		l.Info().Msg(fmt.Sprintf("Success GracefulShutdown no.%d", i))
	}
	l.Info().Msg("Finished GracefulShutdown...")
}
