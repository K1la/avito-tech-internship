package main

import (
	"os"
	"os/signal"
	"syscall"

	prHandler "github.com/K1la/avito-tech-internship/internal/api/handlers/pr"
	teamHandler "github.com/K1la/avito-tech-internship/internal/api/handlers/team"
	userHandler "github.com/K1la/avito-tech-internship/internal/api/handlers/user"
	"github.com/K1la/avito-tech-internship/internal/api/router"
	"github.com/K1la/avito-tech-internship/internal/api/server"
	"github.com/K1la/avito-tech-internship/internal/config"
	"github.com/K1la/avito-tech-internship/internal/repository"
	prRepo "github.com/K1la/avito-tech-internship/internal/repository/pr"
	teamRepo "github.com/K1la/avito-tech-internship/internal/repository/team"
	userRepo "github.com/K1la/avito-tech-internship/internal/repository/user"
	prService "github.com/K1la/avito-tech-internship/internal/service/pr"
	teamService "github.com/K1la/avito-tech-internship/internal/service/team"
	userService "github.com/K1la/avito-tech-internship/internal/service/user"
	"github.com/rs/zerolog"
)

func main() {
	// инициализация логгера
	logger := zerolog.New(zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "2006-01-02 15:04:05",
	}).With().
		Timestamp().
		Logger().
		Level(zerolog.TraceLevel)

	logger.Info().Msg("Starting golang service")

	cfg := config.Init(logger)
	//logger.Info().Interface("cfg", cfg).Msg("cfg in main")
	//logger.Debug().Interface("cfg", cfg).Msg("cfg in main")
	db := repository.NewDB(cfg, logger)

	repoTeam := teamRepo.New(db, logger)
	repoUser := userRepo.New(db, logger)
	repoPR := prRepo.New(db, logger)

	serviceTeam := teamService.New(repoTeam, repoUser, logger)
	serviceUser := userService.New(repoUser, logger)
	servicePR := prService.New(repoPR, repoUser, logger)

	handlerTeam := teamHandler.New(serviceTeam, logger)
	handlerUser := userHandler.New(serviceUser, logger)
	handlerPR := prHandler.New(servicePR, logger)

	r := router.New(handlerTeam, handlerUser, handlerPR)
	s := server.New(cfg.HTTPServer.Address, r)

	logger.Info().Msg("init server")
	// sig channel to handle SIGINT and SIGTERM for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		logger.Info().Msgf("recieved shutting down signal %v. Shutting down...", sig)
	}()

	if err := s.ListenAndServe(); err != nil {
		logger.Fatal().Err(err).Msg("failed to start server")
	}
	logger.Info().Msg("successfully started server on " + cfg.HTTPServer.Address)
}
