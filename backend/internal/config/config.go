package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Server   ServerConfig
	DB       DatabaseConfig
	Redis    RedisConfig
	Kafka    KafkaConfig
	JWT      JWTConfig
	OAuth    OAuthConfig
	Push     PushConfig
	AI       AIConfig
	IAP      IAPConfig
	Ephem    EphemerisConfig
	Encrypt  EncryptionConfig
}

type ServerConfig struct {
	Port string `envconfig:"PORT" default:"8080"`
	Env  string `envconfig:"ENV" default:"development"`
}

type DatabaseConfig struct {
	Host     string `envconfig:"DB_HOST" default:"localhost"`
	Port     int    `envconfig:"DB_PORT" default:"5432"`
	Name     string `envconfig:"DB_NAME" default:"stellara"`
	User     string `envconfig:"DB_USER" default:"stellara"`
	Password string `envconfig:"DB_PASSWORD" required:"true"`
	SSLMode  string `envconfig:"DB_SSL_MODE" default:"disable"`
}

type RedisConfig struct {
	Addr     string `envconfig:"REDIS_ADDR" default:"localhost:6379"`
	Password string `envconfig:"REDIS_PASSWORD"`
	DB       int    `envconfig:"REDIS_DB" default:"0"`
}

type KafkaConfig struct {
	Brokers []string `envconfig:"KAFKA_BROKERS" default:"localhost:9092"`
}

type JWTConfig struct {
	Secret        string        `envconfig:"JWT_SECRET" required:"true"`
	AccessExpiry  time.Duration `envconfig:"JWT_ACCESS_EXPIRY" default:"15m"`
	RefreshExpiry time.Duration `envconfig:"JWT_REFRESH_EXPIRY" default:"720h"`
}

type OAuthConfig struct {
	GoogleClientID    string `envconfig:"GOOGLE_CLIENT_ID"`
	AppleTeamID       string `envconfig:"APPLE_TEAM_ID"`
	AppleKeyID        string `envconfig:"APPLE_KEY_ID"`
	ApplePrivateKey   string `envconfig:"APPLE_PRIVATE_KEY_PATH"`
}

type PushConfig struct {
	FCMCredentialsPath string `envconfig:"FCM_CREDENTIALS_PATH"`
}

type AIConfig struct {
	Provider      string `envconfig:"AI_PROVIDER" default:"anthropic"`
	AnthropicKey  string `envconfig:"ANTHROPIC_API_KEY"`
	OpenAIKey     string `envconfig:"OPENAI_API_KEY"`
}

type IAPConfig struct {
	AppleSharedSecret  string `envconfig:"APPLE_IAP_SHARED_SECRET"`
	AppleIssuerID      string `envconfig:"APPLE_IAP_ISSUER_ID"`
	AppleKeyID         string `envconfig:"APPLE_IAP_KEY_ID"`
	ApplePrivateKey    string `envconfig:"APPLE_IAP_PRIVATE_KEY_PATH"`
	GoogleCredentials  string `envconfig:"GOOGLE_PLAY_CREDENTIALS_PATH"`
}

type EphemerisConfig struct {
	DataPath string `envconfig:"EPHEMERIS_DATA_PATH" default:"./data/ephemeris"`
}

type EncryptionConfig struct {
	Key string `envconfig:"ENCRYPTION_KEY" required:"true"`
}

func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
