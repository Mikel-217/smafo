package startup

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/Mikel-217/smafo/database"

	langhandler "github.com/Mikel-217/smafo/internal/api/language/handler"
	langrepo "github.com/Mikel-217/smafo/internal/api/language/repository"
	langservice "github.com/Mikel-217/smafo/internal/api/language/services"
	"github.com/Mikel-217/smafo/internal/api/middleware"
	oshandler "github.com/Mikel-217/smafo/internal/api/operating_system/handler"
	osrepo "github.com/Mikel-217/smafo/internal/api/operating_system/repository"
	osservice "github.com/Mikel-217/smafo/internal/api/operating_system/services"
	packagetypehandler "github.com/Mikel-217/smafo/internal/api/package_types/handler"
	packagetyperepo "github.com/Mikel-217/smafo/internal/api/package_types/repository"
	packagetypeservice "github.com/Mikel-217/smafo/internal/api/package_types/services"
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

	// ======== Package types ========

	packageTypesRepo := packagetyperepo.CreateNewPackageTypeRepo(db)
	packageTypeService := packagetypeservice.CreateNewPackageTypeService(packageTypesRepo)

	packageTypeHandler := packagetypehandler.CreateNewPackageTypeHandler(packageTypeService)

	muxMainRouter.HandleFunc("GET /package_types/all", packageTypeHandler.HandleGettingAllPackageTypes)
	muxMainRouter.HandleFunc("GET /package_types/{packg_id}/{lang_id}", packageTypeHandler.HandleGettingPackageTypeById)

	// ======== Operatingsystem ========

	osRepo := osrepo.CreateNewOsDbRepo(db)
	osService := osservice.CreateNewOsService(osRepo)

	osHandler := oshandler.CreateNewOsHandler(osService)

	muxMainRouter.HandleFunc("GET /os/all", osHandler.HandleGettingAllOs)
	muxMainRouter.HandleFunc("GET /os/{os_id}", osHandler.HandleGettingOsById)
	muxMainRouter.HandleFunc("GET /os/{os_name}", osHandler.HandleGettingOsByName)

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
