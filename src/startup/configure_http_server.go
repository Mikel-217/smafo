package startup

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/Mikel-217/smafo/database"
	langhandler "github.com/Mikel-217/smafo/internal/language/handler"
	langrepo "github.com/Mikel-217/smafo/internal/language/repository"
	langservice "github.com/Mikel-217/smafo/internal/language/services"
	"github.com/Mikel-217/smafo/internal/middleware"
)

func ConfigureHttpServer(ctx context.Context, db *database.DbHandler) (*http.Server, error) {

	muxMainRouter := http.NewServeMux()

	globalMiddleware := middleware.CreateNewMiddlewareStack(
		middleware.RequestIdMiddleware(),
		middleware.PanicRecoverMiddleware(),
	)

	// ======== Languages ========

	langRepo := langrepo.CreateNewLanguageDbRepo(db)
	langService := langservice.CreateNewLanguageService(langRepo)

	langHandler := langhandler.CreateNewLanguageHandler(langService)

	muxMainRouter.HandleFunc("GET /languages/all", langHandler.HandleGettingAllLanguages)
	muxMainRouter.HandleFunc("GET /languages/{lang_id}", langHandler.HandleGettingLanguageById)

	// ======== Server config ========

	return &http.Server{
		Addr:              os.Getenv("HTTP_ADDRESS"),
		Handler:           globalMiddleware(muxMainRouter),
		ReadHeaderTimeout: 4 * time.Second,
		ReadTimeout:       2 * time.Second,
		WriteTimeout:      1 * time.Second,
		IdleTimeout:       10 * time.Second,
	}, nil
}
