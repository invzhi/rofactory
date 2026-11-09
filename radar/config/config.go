package config

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/inngest/inngestgo"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"
	"github.com/rs/zerolog"

	"github.com/invzhi/rofactory/radar/internal/roblox"
	"github.com/invzhi/rofactory/radar/internal/spaceship"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

type Config struct {
	Debug                bool   `conf:"default:false,env:DEBUG"`
	Address              string `conf:"default::8000,env:ADDRESS"`
	InngestAddress       string `conf:"default::3000,env:INNGEST_ADDRESS"`
	DatabaseURL          string `conf:"required,env:DATABASE_URL"`
	RobloxProxyURL       string `conf:"env:ROBLOX_PROXY"`
	SpaceshipApiKey      string `conf:"required,env:SPACESHIP_API_KEY"`
	SpaceshipApiSecret   string `conf:"required,env:SPACESHIP_API_SECRET"`
	SpaceshipContactID   string `conf:"required,env:SPACESHIP_CONTACT_ID"`
	CloudflareAccountID  string `conf:"required,env:CLOUDFLARE_ACCOUNT_ID"`
	MattermostWebhookURL string `conf:"required,env:MATTERMOST_WEBHOOK_URL"`
}

type AppContext struct {
	Conf       Config
	Logger     zerolog.Logger
	pool       *pgxpool.Pool // TODO: close it.
	Queries    *sqlc.Queries
	Inngest    inngestgo.Client
	Roblox     *roblox.Client
	Spaceship  *spaceship.Client
	Cloudflare *cloudflare.Client
}

func NewAppContext(conf Config) (*AppContext, error) {
	level := zerolog.InfoLevel
	traceLogLevel := tracelog.LogLevelInfo
	if conf.Debug {
		level = zerolog.TraceLevel
		traceLogLevel = tracelog.LogLevelTrace
	}

	logger := zerolog.New(os.Stderr).With().Timestamp().Logger().Level(level)
	if conf.Debug {
		logger = logger.Output(zerolog.NewConsoleWriter())
	}

	config, err := pgxpool.ParseConfig(conf.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("cannot parse config: %w", err)
	}

	config.ConnConfig.Tracer = &tracelog.TraceLog{
		Logger:   pgxLogAdapter{},
		LogLevel: traceLogLevel,
	}

	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	slogger := slog.New(zerolog.NewSlogHandler(logger))
	queries, err := sqlc.NewQueries(ctx, pool, slogger)
	if err != nil {
		return nil, err
	}

	inngest, err := inngestgo.NewClient(inngestgo.ClientOpts{
		AppID:  "rofactory-radar",
		Logger: slogger,
	})
	if err != nil {
		return nil, err
	}

	roblox := roblox.NewClient(roblox.Config{
		Debug:    conf.Debug,
		ProxyURL: conf.RobloxProxyURL,
	})

	spaceship, err := spaceship.NewClient(spaceship.Config{
		Debug:     conf.Debug,
		ApiKey:    conf.SpaceshipApiKey,
		ApiSecret: conf.SpaceshipApiSecret,
		ContactID: conf.SpaceshipContactID,
	})
	if err != nil {
		return nil, err
	}

	cloudflare := cloudflare.NewClient()

	return &AppContext{
		Conf:       conf,
		Logger:     logger,
		pool:       pool,
		Queries:    queries,
		Inngest:    inngest,
		Roblox:     roblox,
		Spaceship:  spaceship,
		Cloudflare: cloudflare,
	}, nil
}

type TxFunc func(*sqlc.Queries) error

func (a *AppContext) DoTx(ctx context.Context, f TxFunc) error {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	// nolint: errcheck
	defer tx.Rollback(ctx)

	err = f(a.Queries.WithTx(tx))
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
