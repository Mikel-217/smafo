package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mikel-217/smafo/database"
	"github.com/Mikel-217/smafo/startup"
	"github.com/Mikel-217/smafo/utils"
)

const (
	EXIT_OK      = 0
	EXIT_FAILURE = 1
)

func main() {

	ctx := context.Background()

	dbHandler, err := database.CreateNewDbHandler()

	if err != nil {
		utils.Log(utils.Error, err.Error())
		os.Exit(EXIT_FAILURE)
	}

	// Setup the database
	if err := dbHandler.ConfigureDatabase(); err != nil {
		utils.Log(utils.Error, err.Error())
		os.Exit(EXIT_FAILURE)
	}

	server, err := startup.ConfigureHttpServer(ctx, dbHandler)

	if err != nil {
		utils.Log(utils.Error, err.Error())
		os.Exit(EXIT_FAILURE)
	}

	// ===================== Gracefull shutdown handling =====================

	// This is a bit messy, but yeah. Maybe refactor this
	go func() {
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			utils.Log(utils.Error, err.Error())
		}
		utils.Log(utils.Warn, "Stopping")
	}()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	<-signalChan

	// Create a shutdown ctx
	shutdownCtx, release := context.WithTimeout(ctx, 20*time.Second)

	defer release()

	if err := server.Shutdown(shutdownCtx); err != nil {
		utils.Log(utils.Warn, err.Error())
	}
}
