package mongo

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Config struct {
	URI         string
	Database    string
	Timeout     time.Duration
	MaxPoolSize uint64
	MinPoolSize uint64
	ReplicaSet  string
	Auth        *AuthConfig
	TLS         *TLSConfig
}

type AuthConfig struct {
	Username   string
	Password   string
	AuthSource string
}

type TLSConfig struct {
	CertFile           string
	KeyFile            string
	CAFile             string
	InsecureSkipVerify bool
}

type Compression string

const (
	Snappy Compression = "snappy"
	Zlib   Compression = "zlib"
	Zstd   Compression = "zstd"
)

type Option func(*Config)

type Client struct {
	raw    *mongo.Client
	config Config
}

func defaultConfig(uri string) Config {
	return Config{
		URI:     uri,
		Timeout: 10 * time.Second,
	}
}

func WithTimeout(d time.Duration) Option {
	return func(c *Config) { c.Timeout = d }
}

func WithAuth(username, password string) Option {
	return func(c *Config) {
		c.Auth = &AuthConfig{Username: username, Password: password}
	}
}

func WithReplicaSet(name string) Option {
	return func(c *Config) { c.ReplicaSet = name }
}

func WithMaxPoolSize(size uint64) Option {
	return func(c *Config) { c.MaxPoolSize = size }
}

func WithMinPoolSize(size uint64) Option {
	return func(c *Config) { c.MinPoolSize = size }
}

func WithCompression(c Compression) Option {
	return func(cfg *Config) {
		// Compression is typically configured via URI in driver v2
	}
}

func Connect(ctx context.Context, uri string, opts ...Option) (*Client, error) {
	cfg := defaultConfig(uri)
	for _, opt := range opts {
		opt(&cfg)
	}
	return connectWithConfig(ctx, cfg)
}

func ConnectWithConfig(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	return connectWithConfig(ctx, cfg)
}

func connectWithConfig(ctx context.Context, cfg Config) (*Client, error) {
	clientOpts, err := buildClientOptions(cfg)
	if err != nil {
		return nil, fmt.Errorf("building client options: %w", err)
	}

	connectCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	raw, err := mongo.Connect(clientOpts)
	if err != nil {
		return nil, fmt.Errorf("connecting to MongoDB: %w", err)
	}

	if err := raw.Ping(connectCtx, nil); err != nil {
		_ = raw.Disconnect(ctx)
		return nil, fmt.Errorf("pinging MongoDB: %w", err)
	}

	return &Client{raw: raw, config: cfg}, nil
}

func buildClientOptions(cfg Config) (*options.ClientOptions, error) {
	opts := options.Client().ApplyURI(cfg.URI)

	if cfg.Timeout > 0 {
		opts.SetConnectTimeout(cfg.Timeout)
		opts.SetServerSelectionTimeout(cfg.Timeout * 3)
	}

	if cfg.MaxPoolSize > 0 {
		opts.SetMaxPoolSize(cfg.MaxPoolSize)
	}
	if cfg.MinPoolSize > 0 {
		opts.SetMinPoolSize(cfg.MinPoolSize)
	}
	if cfg.ReplicaSet != "" {
		opts.SetReplicaSet(cfg.ReplicaSet)
	}

	if cfg.Auth != nil {
		cred := options.Credential{
			Username: cfg.Auth.Username,
			Password: cfg.Auth.Password,
		}
		if cfg.Auth.AuthSource != "" {
			cred.AuthSource = cfg.Auth.AuthSource
		}
		opts.SetAuth(cred)
	}

	if cfg.TLS != nil {
		tlsCfg, err := buildTLSConfig(cfg.TLS)
		if err != nil {
			return nil, err
		}
		opts.SetTLSConfig(tlsCfg)
	}

	return opts, nil
}

func buildTLSConfig(cfg *TLSConfig) (*tls.Config, error) {
	tlsCfg := &tls.Config{
		InsecureSkipVerify: cfg.InsecureSkipVerify,
	}

	if cfg.CertFile != "" && cfg.KeyFile != "" {
		cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("loading TLS cert: %w", err)
		}
		tlsCfg.Certificates = []tls.Certificate{cert}
	}

	if cfg.CAFile != "" {
		caCert, err := os.ReadFile(cfg.CAFile)
		if err != nil {
			return nil, fmt.Errorf("reading CA file: %w", err)
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(caCert)
		tlsCfg.RootCAs = pool
	}

	return tlsCfg, nil
}

func (c *Client) Database(name string) *mongo.Database {
	return c.raw.Database(name)
}

func (c *Client) Ping(ctx context.Context) error {
	return c.raw.Ping(ctx, nil)
}

func (c *Client) Disconnect(ctx context.Context) error {
	return c.raw.Disconnect(ctx)
}

func (c *Client) Raw() *mongo.Client {
	return c.raw
}
