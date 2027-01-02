package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	GatewayAddr         string
	DBDSN               string
	JWTSecret           string
	BillingGRPCURL      string
	BillingGRPCEndpoint string
	BillingHTTPEndpoint string
	BillingStoreType    string
	BillingDBDSN        string
	KafkaBrokers        string
	KafkaTopic          string
	CalcKafkaGroup      string
	ReceiverAddr        string
	DeviceWSURL         string
	DeviceCount         int
}

func Load() (*Config, error) {
	if err := loadDotEnv(); err != nil {
		return nil, err
	}

	cfg := &Config{
		GatewayAddr:         getEnv("GATEWAY_ADDR", ":6000"),
		DBDSN:               getEnv("DB_DSN", ""),
		JWTSecret:           getEnv("JWT_SECRET", "change-me"),
		BillingGRPCURL:      getEnv("BILLING_GRPC_URL", "localhost:13002"),
		BillingGRPCEndpoint: getEnv("BILLING_GRPC_ENDPOINT", ":3001"),
		BillingHTTPEndpoint: getEnv("BILLING_HTTP_ENDPOINT", ":4000"),
		BillingStoreType:    getEnv("BILLING_STORE_TYPE", "postgres"),
		BillingDBDSN:        getEnv("BILLING_DB_DSN", ""),
		KafkaBrokers:        getEnv("KAFKA_BROKERS", "localhost:19093"),
		KafkaTopic:          getEnv("KAFKA_TOPIC", "patientVitals"),
		CalcKafkaGroup:      getEnv("CALC_KAFKA_GROUP", "vitals-calculator"),
		ReceiverAddr:        getEnv("RECEIVER_ADDR", ":30000"),
		DeviceWSURL:         getEnv("DEVICE_WS_URL", "ws://localhost:13001/ws"),
		DeviceCount:         getEnvInt("DEVICE_COUNT", 20),
	}

	return cfg, nil
}

func loadDotEnv() error {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func getEnv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}

	return v
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	res, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return res
}
