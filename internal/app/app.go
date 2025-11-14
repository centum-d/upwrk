// Package app configures and runs application.
package app

import (
	"embed"
	"fmt"
	"github.com/ggicci/httpin"
	"github.com/go-chi/cors"
	"github.com/go-chi/jwtauth/v5"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"upwrk/internal/config"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/v5/middleware"

	"upwrk/pkg/httpserver"
	"upwrk/pkg/logger"
	"upwrk/pkg/sqlite"

	handler "upwrk/internal/controller/http"

	authService "upwrk/internal/auth/service"
	userRepo "upwrk/internal/user/repository/sqlite"
	userService "upwrk/internal/user/service"

	feedRepo "upwrk/internal/feed/repository/sqlite"
	feedService "upwrk/internal/feed/service"

	optiRepo "upwrk/internal/opti/repository/sqlite"

	jobRepo "upwrk/internal/job/repository/sqlite"
	jobService "upwrk/internal/job/service"

	filterRepo "upwrk/internal/filter/repository/sqlite"
	filterService "upwrk/internal/filter/service"

	scheduleService "upwrk/internal/scheduler/service"
)

func init() {
	// Register a directive named "path" to retrieve values from `chi.URLParam`,
	// i.e. decode path variables.
	httpin.UseGochiURLParam("path", chi.URLParam)
}

var embeddedFS embed.FS

// Run creates objects via constructors.
func Run(cfg *config.Config) {
	l := logger.New("info")

	// Repository
	d, err := sqlite.New(cfg.SQLite.URL)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - sqlite.New: %w", err))
	}

	defer d.Close()

	// HTTP Server
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(middleware.Heartbeat("/ping"))
	//r.Use(middleware.AllowContentType("application/json"))

	// Basic CORS
	// for more ideas, see: https://developer.github.com/v3/#cross-origin-resource-sharing
	r.Use(cors.Handler(cors.Options{
		// AllowedOrigins:   []string{"https://foo.com"}, // Use this to allow specific origin hosts
		AllowedOrigins: []string{"https://*", "http://*"},
		// AllowOriginFunc:  func(r *http.Request, origin string) bool { return true },
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	// Initialize repositories
	uRepo := userRepo.NewUserRepo(d)
	fdRepo := feedRepo.NewFeedRepo(d)
	jRepo := jobRepo.NewJobRepo(d)
	frRepo := filterRepo.NewFilterRepo(d)
	oRepo := optiRepo.NewOptiRepo(d)

	// Initialize services3
	aService := authService.NewAuthService(l, uRepo)
	uService := userService.NewUserService(l, uRepo)
	fdService := feedService.NewFeedService(l, fdRepo)
	jService := jobService.NewJobService(l, jRepo)
	frService := filterService.NewFilterService(l, frRepo)

	ss := scheduleService.NewSchedulerService(l, fdRepo, jRepo, oRepo)
	err = ss.Run()
	if err != nil {
		l.Error(err)
		os.Exit(1)
	}

	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			handler.NewAuthHandler(r, l, aService)
			handler.NewRssHandler(r, l, frService, jService)

			r.Group(func(r chi.Router) {
				// Seek, verify and validate JWT tokens
				r.Use(jwtauth.Verifier(aService.TokenAuth))

				// Handle valid / invalid tokens. In this example, we use
				// the provided authenticator middleware, but you can write your
				// own very easily, look at the Authenticator method in jwtauth.go
				// and tweak it, its not scary.
				r.Use(jwtauth.Authenticator)

				// Initialize handlers
				handler.NewUserHandler(r, l, uService)
				handler.NewFeedHandler(r, l, fdService)
				handler.NewJobHandler(r, l, fdService, jService)
				handler.NewFilterHandler(r, l, fdService, frService, jService)
			})
		})
	})

	// K8s probe
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	//r.Get("/", func(w http.ResponseWriter, r *http.Request) {
	//	w.WriteHeader(http.StatusOK)
	//	w.Write([]byte("Hello World!"))
	//})

	FileServerSPA(r, "/", "./ui/dist/")

	httpServer := httpserver.New(r, httpserver.Port(cfg.HTTP.Port))

	l.Info("Started on port: " + cfg.HTTP.Port)

	// Waiting signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		l.Info("app - Run - signal: " + s.String())
	case err = <-httpServer.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	// Shutdown
	err = httpServer.Shutdown()
	if err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}
}

// FileServer para SPA
func FileServerSPA(r chi.Router, public string, static string) {
	if strings.ContainsAny(public, "{}*") {
		panic("FileServer does not permit URL parameters.")
	}

	root, _ := filepath.Abs(static)
	if _, err := os.Stat(root); os.IsNotExist(err) {
		panic("Static Documents Directory Not Found")
	}

	fs := http.StripPrefix(public, http.FileServer(http.Dir(root)))

	if public != "/" && public[len(public)-1] != '/' {
		r.Get(public, http.RedirectHandler(public+"/", 301).ServeHTTP)
		public += "/"
	}

	r.Get(public+"*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file := strings.Replace(r.RequestURI, public, "/", 1)
		if _, err := os.Stat(root + file); os.IsNotExist(err) {
			http.ServeFile(w, r, path.Join(root, "index.html"))
			return
		}
		fs.ServeHTTP(w, r)
	}))
}
