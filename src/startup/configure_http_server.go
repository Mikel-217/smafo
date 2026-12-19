package startup

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/Mikel-217/smafo/database"
)

func ConfigureHttpServer(ctx context.Context, db *database.DbHandler) (*http.Server, error) {

	muxMainRouter := http.NewServeMux()

	return &http.Server{
		Addr: os.Getenv("HTTP_ADDRESS"),
		// TODO (MK): add middleware here!
		Handler:           muxMainRouter,
		ReadHeaderTimeout: 4 * time.Second,
		ReadTimeout:       2 * time.Second,
		WriteTimeout:      1 * time.Second,
		IdleTimeout:       10 * time.Second,
	}, nil
}
