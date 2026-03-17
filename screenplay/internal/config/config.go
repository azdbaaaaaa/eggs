package config

// Config is the root application config for screenplay-api.
type Config struct {
	Server ServerConfig
	Mongo  MongoConfig
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Host string
	Port int
}

// MongoConfig holds MongoDB client configuration.
type MongoConfig struct {
	URI      string
	Database string
}

// Default returns a minimal default config for local development.
func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
		Mongo: MongoConfig{
			URI:      "mongodb://localhost:27017",
			Database: "screenplay",
		},
	}
}
