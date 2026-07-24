package config

import (
	"database/sql"
	"log/slog"
	"os"

	"github.com/inngest/inngestgo"
	"github.com/rs/zerolog"
	_ "modernc.org/sqlite"

	"github.com/invzhi/rofactory/radar/internal/roblox"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

type Config struct {
	Debug          bool   `conf:"default:false,env:DEBUG"`
	InngestAddress string `conf:"default::3000,env:INNGEST_ADDRESS"`
	RobloxProxyURL string `conf:"env:ROBLOX_PROXY"`
	DatabaseURL    string `conf:"default:db.sqlite3?_pragma=journal_mode(WAL)&_txlock=immediate,env:DATABASE_URL"`
}

type AppContext struct {
	Conf    Config
	Logger  zerolog.Logger
	db      *sql.DB
	Queries *sqlc.Queries
	Inngest inngestgo.Client
	Roblox  *roblox.Client
}

func NewAppContext(conf Config) (*AppContext, error) {
	level := zerolog.InfoLevel
	if conf.Debug {
		level = zerolog.TraceLevel
	}

	logger := zerolog.New(os.Stderr).With().Timestamp().Logger().Level(level)
	if conf.Debug {
		logger = logger.Output(zerolog.NewConsoleWriter())
	}

	db, err := sql.Open("sqlite", conf.DatabaseURL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	queries, err := sqlc.NewQueries(db)
	if err != nil {
		return nil, err
	}

	inngest, err := inngestgo.NewClient(inngestgo.ClientOpts{
		AppID:  "rofactory",
		Dev:    inngestgo.BoolPtr(conf.Debug),
		Logger: slog.New(zerolog.NewSlogHandler(logger)),
	})
	if err != nil {
		return nil, err
	}

	roblox := roblox.NewClient(roblox.Config{
		Debug:    conf.Debug,
		ProxyURL: conf.RobloxProxyURL,
	})

	return &AppContext{
		Conf:    conf,
		Logger:  logger,
		db:      db,
		Queries: queries,
		Inngest: inngest,
		Roblox:  roblox,
	}, nil
}

type TxFunc func(*sqlc.Queries) error

func (a *AppContext) DoTx(f TxFunc) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	// nolint: errcheck
	defer tx.Rollback()

	err = f(a.Queries.WithTx(tx))
	if err != nil {
		return err
	}

	return tx.Commit()
}
