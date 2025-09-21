package configs

import (
	"github.com/go-chi/jwtauth"
	"github.com/spf13/viper"
)

type Config struct {

	// Server
	Host string `mapstructure:"WEB_SERVER_HOST"`
	Port int    `mapstructure:"WEB_SERVER_PORT"`
	// GrpcServerPort string
	// GrpcClientPort string
	// WebServerPort  string

	// PostgreSQL
	DBUser     string `mapstructure:"POSTGRES_USER"`
	DBPassword string `mapstructure:"POSTGRES_PASSWORD"`
	DBPort     string `mapstructure:"POSTGRES_PORT"`
	DBName     string `mapstructure:"POSTGRES_NAME"`

	DBDriver string `mapstructure:"DB_DRIVER"`
	DBHost   string `mapstructure:"DB_HOST"`

	// JWT
	JWTSecret    string `mapstructure:"JWT_SECRET"`
	JWTExpiresIn int    `mapstructure:"JWT_EXPIRESIN"`
	TokenAuth    *jwtauth.JWTAuth

	// // Redis
	// RedisAddr     string
	// RedisPassword string
	// RedisDB       int

	// // Kafka
	// KafkaBrokers []string // lista de brokers: ["localhost:9092", "kafka:9092"]
	// KafkaTopic   string
	// KafkaGroupID string // se for consumidor

	// // MongoDB
	// MongoURI      string // exemplo: "mongodb://user:pass@localhost:27017"
	// MongoDatabase string
}

func LoadConfig(path string) (*Config, error) {
	var cfg *Config
	viper.SetConfigName("app_config")
	viper.SetConfigType("env")
	viper.AddConfigPath(path)
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}

	err = viper.Unmarshal(&cfg)
	if err != nil {
		panic(err)
	}
	cfg.TokenAuth = jwtauth.New("HS256", []byte(cfg.JWTSecret), nil)
	return cfg, nil
}
