package postgres

import (
	"context"
	"fmt"
	"shop_api/internal/core/apperrors"

	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type DBTX interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)

	CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error)
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults

	Exec(ctx context.Context, sql string, arguments ...interface{}) (commandTag pgconn.CommandTag, err error)
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
}

type Config struct {
	MaxConnections int `yaml:"max_connections"`
	MinConnections int `yaml:"min_connections"`

	CreatePoolRetrys   int           `yaml:"create_pool_retry"`
	CreatePoolTimeount time.Duration `yaml:"create_pool_timeout"`
	BackoffRetry       int           `yaml:"backoff_retry"`

	User     string `env:"POSTGRES_USER"`
	Database string `env:"POSTGRES_DB"`
	Password string `env:"POSTGRES_PASSWORD"`
	Host     string `env:"POSTGRES_HOST"`
	Port     int    `env:"POSTGRES_PORT"`
}

func (c Config) dsn() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", c.User, c.Password, c.Host, c.Port, c.Database)
}

func (c Config) toPgxPoolConfig() (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(c.dsn())
	if err != nil {
		return nil, fmt.Errorf("toPgxPoolConfig: %w", err)
	}

	cfg.MaxConns = int32(c.MaxConnections)
	cfg.MinConns = int32(c.MinConnections)

	return cfg, nil
}

type Client struct {
	*pgxpool.Pool
}

func NewClient(
	ctx context.Context,
	logger *zap.Logger,
	c Config,
) (*Client, error) {
	pool, err := connectToPool(ctx, logger, c)
	if err != nil {
		return nil, fmt.Errorf("new pg client: %w", err)
	}

	return &Client{
		Pool: pool,
	}, nil
}

func connectToPool(
	ctx context.Context,
	logger *zap.Logger,
	c Config,
) (pool *pgxpool.Pool, err error) {
	timeout := c.CreatePoolTimeount

	poolCfg, err := c.toPgxPoolConfig()
	if err != nil {
		return nil, fmt.Errorf("initPool: %w", err)
	}

	logger.Debug(
		"connecton stirng postgres",
		zap.String("dsn", poolCfg.ConnString()),
	)

	if c.CreatePoolRetrys == 0 {
		return nil, fmt.Errorf("%w create pool retrys count", apperrors.ErrEmpty)
	}

	for attempt := range c.CreatePoolRetrys {
		ctxCreatePool, cancel := context.WithTimeout(ctx, timeout)

		prepConn := time.Now()
		pool, err = pgxpool.NewWithConfig(ctxCreatePool, poolCfg)

		logger.Info(
			"connectin to database",
			zap.Int("connection attempt", attempt+1),
			zap.Duration("connecting time", time.Since(prepConn)),
		)

		if err == nil {
			cancel()
			break
		}

		timeout *= time.Duration(c.BackoffRetry)

		cancel()
	}

	if pool == nil {
		return nil, apperrors.ErrInternal
	}

	return
}

func (c Client) CloseClient() {
	c.Close()
}
