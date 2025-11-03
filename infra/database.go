package infra

import (
	"context"
	"fmt"
	"github.com/rs/zerolog/log"
	"time"

	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoConfig struct {
	Hosts      []string              `mapstructure:"hosts"`
	Port       string                `mapstructure:"port"`
	Username   string                `mapstructure:"username"`
	Password   string                `mapstructure:"password"`
	Database   string                `mapstructure:"database"`
	AuthSource string                `mapstructure:"authsource"`
	Timeout    time.Duration         `mapstructure:"timeout"`
	Connection MongoConnectionConfig `mapstructure:"connection"`
}

type MongoConnectionConfig struct {
	MaxOpen *uint64 `mapstructure:"maxopen"`
	MaxIdle *uint64 `mapstructure:"maxidle"`
}

var MongoDB *mongo.Database

func InitMongoDB(configKey string, appName string) *mongo.Database {
	dbCfg, err := NewMongoDBConfig(configKey)
	if err != nil {
		panic("failed to read mongodb config")
	}

	fmt.Println(dbCfg, "init mongoConnect db with configKey = %s", configKey)

	clientOptions := options.Client()

	clientOptions.SetHosts(dbCfg.Hosts)
	clientOptions.SetAuth(options.Credential{
		Username:   dbCfg.Username,
		Password:   dbCfg.Password,
		AuthSource: dbCfg.AuthSource,
	})

	clientOptions.SetAppName(appName)
	clientOptions.SetConnectTimeout(dbCfg.Timeout)

	if dbCfg.Connection.MaxOpen != nil {
		clientOptions.SetMaxPoolSize(*dbCfg.Connection.MaxOpen)
	} else {
		clientOptions.SetMaxPoolSize(20)
	}

	if dbCfg.Connection.MaxIdle != nil {
		clientOptions.SetMinPoolSize(*dbCfg.Connection.MaxIdle)
	} else {
		clientOptions.SetMinPoolSize(2)
	}

	ctx := context.Background()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		panic("failed to connect mongodb")
	}

	return client.Database(dbCfg.Database)
}

func NewMongoDBConfig(configKey string) (*MongoConfig, error) {
	var dbCfg MongoConfig
	err := viper.UnmarshalKey(configKey, &dbCfg)
	if err != nil {
		return nil, err
	}

	// Handle hosts as string if not parsed as array
	if len(dbCfg.Hosts) == 0 {
		hostsKey := fmt.Sprintf("%s.%s", configKey, "hosts")
		hostsStr := viper.GetString(hostsKey)
		if hostsStr != "" {
			// Split comma-separated hosts
			hosts := make([]string, 0)
			for _, host := range splitAndTrim(hostsStr, ",") {
				if host != "" {
					hosts = append(hosts, host)
				}
			}
			dbCfg.Hosts = hosts
		}
	}

	return &dbCfg, nil
}

func splitAndTrim(s, sep string) []string {
	parts := make([]string, 0)
	for _, part := range split(s, sep) {
		trimmed := trim(part)
		if trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return parts
}

func split(s, sep string) []string {
	if s == "" {
		return []string{}
	}
	result := make([]string, 0)
	start := 0
	for i := 0; i < len(s); i++ {
		if i+len(sep) <= len(s) && s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	result = append(result, s[start:])
	return result
}

func trim(s string) string {
	start := 0
	end := len(s)

	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}

	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}

	return s[start:end]
}

func CloseMongoDB() error {
	if MongoDB != nil {
		if err := MongoDB.Client().Disconnect(context.Background()); err != nil {
			log.Logger.Error().Msg(fmt.Sprintf("Error disconnecting MongoDB: %v\n", err))
			return err
		}
		log.Logger.Info().Msg("Successfully Disconnect MongoDB")
	}
	return nil
}
