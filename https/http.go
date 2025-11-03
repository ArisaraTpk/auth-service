package https

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"simple-gateway/infra"
	"simple-gateway/internal/adapters/handler"
	"simple-gateway/internal/adapters/repository"
	"simple-gateway/internal/core/services"
	"simple-gateway/middleware/auth"
	"simple-gateway/middleware/graceful"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

var (
	server   *http.Server
	shutdown = &graceful.Shutdown{}
	cronSvc  *services.UserCounterService
)

func InitRoutes() {
	r := gin.New()

	// Health check endpoint
	bindHealth(r)

	bindRegister(r)
	bindLogin(r)

	groupApi := r.Group("/api", auth.JWTAuthMiddleware())
	bindFetchUserById(groupApi)
	bindFetchListUser(groupApi)
	bindUpdateUser(groupApi)
	bindDeleteUser(groupApi)

	startUserCounterService()

	log.Logger.Info().Msg("Service Starting")
	go gracefulShutdown()

	appPort := viper.GetString("service.port")
	server = &http.Server{
		Addr:    ":" + appPort,
		Handler: r.Handler(),
	}
	// service connections
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Logger.Error().Err(err).Msg("Start run error")
	}

}

func ServerClose() error {
	if err := server.Shutdown(context.Background()); err != nil {
		log.Logger.Error().Err(err).Msg("Server Shutdown error")
	}
	return nil
}

func gracefulShutdown() {
	//// Setup graceful shutdown
	shutdown.BindShutdown(cronSvc.Stop)
	shutdown.BindShutdown(ServerClose)
	shutdown.BindShutdown(infra.CloseMongoDB)

	// wait signal to close all
	gracefulStop := make(chan os.Signal, 1)
	signal.Notify(gracefulStop, syscall.SIGINT, syscall.SIGTERM)
	<-gracefulStop

	l := log.Logger
	l.Info().Msg("Received signal to close all")
	l.Info().Msg("Shutting down server...")
	shutdown.CloseAll()
	l.Info().Msg("Closed all")
}

func startUserCounterService() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()
	userRepo := repository.NewUserRepo(infra.MongoDB)
	counterService := services.NewUserCounterService(userRepo, logger, 10*time.Second)
	counterService.Run()

	cronSvc = counterService
}

func bindHealth(r *gin.Engine) {
	healthHdl := handler.NewHealthHdl()
	r.GET("/health", healthHdl.Health)
}

func bindRegister(r *gin.Engine) {
	validate := validator.New()
	userRepo := repository.NewUserRepo(infra.MongoDB)
	registerSvc := services.NewRegisterSvc(userRepo, validate)
	registerHdl := handler.NewRegisterHdl(registerSvc)
	r.POST("/register", registerHdl.Register)
}

func bindLogin(r *gin.Engine) {
	validate := validator.New()
	userRepo := repository.NewUserRepo(infra.MongoDB)
	loginSvc := services.NewLoginSvc(userRepo, validate)
	loginHdl := handler.NewLoginHdl(loginSvc)
	r.POST("/login", loginHdl.Login)
}

func bindFetchUserById(r *gin.RouterGroup) {
	validate := validator.New()
	userRepo := repository.NewUserRepo(infra.MongoDB)
	fetchUserByIdSvc := services.NewFetchUserByIdSvc(userRepo, validate)
	fetchUserByIdHdl := handler.NewFetchUserByIdHdl(fetchUserByIdSvc)
	r.GET("/user/:id", fetchUserByIdHdl.FetchUserById)
}

func bindFetchListUser(r *gin.RouterGroup) {
	validate := validator.New()
	userRepo := repository.NewUserRepo(infra.MongoDB)
	fetchListUserSvc := services.NewFetchListUserSvc(userRepo, validate)
	fetchListUserHdl := handler.NewFetchListUserHdl(fetchListUserSvc)
	r.GET("/users", fetchListUserHdl.FetchListUser)
}

func bindUpdateUser(r *gin.RouterGroup) {
	validate := validator.New()
	userRepo := repository.NewUserRepo(infra.MongoDB)
	updateUserSvc := services.NewUpdateUserSvc(userRepo, validate)
	updateUserHdl := handler.NewUpdateUserHdl(updateUserSvc)
	r.PUT("/user/:id", updateUserHdl.UpdateUser)
}

func bindDeleteUser(r *gin.RouterGroup) {
	validate := validator.New()
	userRepo := repository.NewUserRepo(infra.MongoDB)
	deleteUserSvc := services.NewDeleteUserSvc(userRepo, validate)
	deleteUserHdl := handler.NewDeleteUserHdl(deleteUserSvc)
	r.DELETE("/user/:id", deleteUserHdl.DeleteUser)
}
