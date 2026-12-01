package config

import (
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validConfig() *Config {
	return &Config{
		Port:           "8080",
		Env:            "development",
		MongoURI:       "mongodb://localhost:27017",
		MongoDBName:    "flashsale",
		RedisAddr:      "localhost:6379",
		AWSSQSQueueURL: "http://localhost/queue",
		AllowedOrigins: "http://localhost:8080",
	}
}

func TestRedisOptionsParsesTLSURL(t *testing.T) {
	cfg := validConfig()
	cfg.RedisURL = "rediss://demo-user:demo-password@redis.example.com:6380/0"

	options, err := cfg.RedisOptions()
	require.NoError(t, err)
	assert.Equal(t, "redis.example.com:6380", options.Addr)
	assert.Equal(t, "demo-user", options.Username)
	assert.Equal(t, "demo-password", options.Password)
	assert.NotNil(t, options.TLSConfig)
}

func TestRedisOptionsRejectsInvalidURL(t *testing.T) {
	cfg := validConfig()
	cfg.RedisURL = "not-a-redis-url"

	_, err := cfg.RedisOptions()
	assert.ErrorContains(t, err, "parse REDIS_URL")
}

func TestRedisOptionsUsesAddressWhenURLIsUnset(t *testing.T) {
	cfg := validConfig()
	cfg.RedisPassword = "local-password"

	options, err := cfg.RedisOptions()
	require.NoError(t, err)
	assert.Equal(t, "localhost:6379", options.Addr)
	assert.Equal(t, "local-password", options.Password)
	assert.Equal(t, redis.Options{}.DB, options.DB)
}

func TestProductionRejectsDevelopmentAuthentication(t *testing.T) {
	cfg := validConfig()
	cfg.Env = "production"
	cfg.FirebaseDevMode = true
	assert.ErrorContains(t, cfg.Validate(), "FIREBASE_DEV_MODE")
}

func TestProductionRequiresFirebaseCredentials(t *testing.T) {
	cfg := validConfig()
	cfg.Env = "production"
	cfg.FirebaseDevMode = false
	cfg.AWSSQSQueueURL = "https://sqs.us-east-1.amazonaws.com/123/demo"
	assert.ErrorContains(t, cfg.Validate(), "FIREBASE_CREDENTIALS_PATH")
}

func TestProductionRejectsLocalAWSAndHTTPQueueEndpoints(t *testing.T) {
	cfg := validConfig()
	cfg.Env = "production"
	cfg.FirebaseDevMode = false
	cfg.FirebaseCredsPath = "/etc/secrets/firebase.json"
	cfg.AWSEndpoint = "http://localstack:4566"
	assert.ErrorContains(t, cfg.Validate(), "AWS_ENDPOINT")

	cfg.AWSEndpoint = ""
	assert.ErrorContains(t, cfg.Validate(), "AWS_SQS_QUEUE_URL must use HTTPS")
}

func TestProductionRejectsWildcardCORS(t *testing.T) {
	cfg := validConfig()
	cfg.Env = "production"
	cfg.AllowedOrigins = "*"
	assert.ErrorContains(t, cfg.Validate(), "ALLOWED_ORIGINS")
}
