package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/markormesher/atlas/internal/api"
	"github.com/markormesher/atlas/internal/api_gen/atlas/v1/atlasv1connect"
	"github.com/markormesher/atlas/internal/config"
	"github.com/markormesher/atlas/internal/core"
	"github.com/markormesher/atlas/internal/database"
	"github.com/markormesher/atlas/internal/logging"
	"github.com/markormesher/atlas/internal/spa"
)

var l = logging.Logger

func main() {
	// config
	cfg, err := config.GetConfig()
	if err != nil {
		l.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// db init
	pool, err := pgxpool.New(context.Background(), cfg.PostgresConnectionStr)
	if err != nil {
		l.Error("failed to init database connection pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	l.Info("checking database connectivity")
	attemptsLeft := 5
	for {
		err = pool.Ping(context.Background())
		if err != nil {
			l.Error("failed to connect to database", "error", err)
			if attemptsLeft > 0 {
				l.Info("retrying in 2 seconds")
				time.Sleep(time.Duration(2) * time.Second)
			} else {
				os.Exit(1)
			}
		} else {
			break
		}
	}
	l.Info("database connectivity okay")

	db := database.New(pool)

	l.Info("migrating database")
	err = db.Migrate(context.Background(), "/app/sql/migrations")
	if err != nil {
		l.Error("failed to mirgate database", "error", err)
		os.Exit(1)
	}
	l.Info("database migration completed")

	// core logic
	core := core.Core{
		Config: cfg,
		DB:     db,
	}

	// server setup
	mux := http.NewServeMux()
	apiServer := api.NewApiServer(&core)

	connectServer := connect.NewServer(apiServer.AuthInterceptor())
	atlasv1connect.RegisterAtlasServiceHandler(connectServer, apiServer)
	connecthttp.Mount(mux, connectServer)

	// auth & login
	mux.Handle("/login", apiServer.LoginHandler())

	// frontend server
	appServer := spa.SinglePageApp{
		ContentBase: cfg.FrontendDistPath,
		IndexPage:   "index.html",
	}
	mux.Handle("/", appServer.Handler())

	err = http.ListenAndServe("0.0.0.0:8080", mux)
	if err != nil {
		l.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}
