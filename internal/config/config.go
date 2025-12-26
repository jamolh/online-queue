package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Telegram TelegramConfig
	Database DatabaseConfig
	Rating   RatingConfig
}

type AppConfig struct {
	Env      string
	Port     int
	LogLevel string
}

type TelegramConfig struct {
	BotToken string
	Timeout  int
}

type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	DBName          string
	SSLMode         string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime int
}

type RatingConfig struct {
	PointsPerOrder       int
	BonusFast5Min        int
	BonusFast10Min       int
	Bonus50OrdersDay     int
	Bonus200OrdersWeek   int
	PenaltySlow30Min     int
	Penalty3CancelledDay int
}

func Load() (*Config, error) {
	// Загрузка .env файла (игнорируем ошибку если файл не существует)
	_ = godotenv.Load()

	// Настройка viper для чтения конфига
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	// Автоматическое переопределение из env переменных
	viper.AutomaticEnv()

	// Чтение конфига
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: Config file not found, using environment variables and defaults: %v", err)
	}

	cfg := &Config{}

	// App config
	cfg.App.Env = getEnvOrDefault("APP_ENV", viper.GetString("app.env"), "development")
	cfg.App.Port = getEnvIntOrDefault("APP_PORT", viper.GetInt("app.port"), 8080)
	cfg.App.LogLevel = getEnvOrDefault("LOG_LEVEL", viper.GetString("app.log_level"), "info")

	// Telegram config
	cfg.Telegram.BotToken = getEnvOrDefault("TELEGRAM_BOT_TOKEN", viper.GetString("telegram.bot_token"), "")
	cfg.Telegram.Timeout = getEnvIntOrDefault("TELEGRAM_TIMEOUT", viper.GetInt("telegram.timeout"), 60)

	// Database config
	cfg.Database.Host = getEnvOrDefault("DB_HOST", viper.GetString("database.host"), "localhost")
	cfg.Database.Port = getEnvIntOrDefault("DB_PORT", viper.GetInt("database.port"), 5432)
	cfg.Database.User = getEnvOrDefault("DB_USER", viper.GetString("database.user"), "postgres")
	cfg.Database.Password = getEnvOrDefault("DB_PASSWORD", viper.GetString("database.password"), "")
	cfg.Database.DBName = getEnvOrDefault("DB_NAME", viper.GetString("database.dbname"), "online_queue")
	cfg.Database.SSLMode = getEnvOrDefault("DB_SSLMODE", viper.GetString("database.sslmode"), "disable")
	cfg.Database.MaxIdleConns = viper.GetInt("database.max_idle_conns")
	cfg.Database.MaxOpenConns = viper.GetInt("database.max_open_conns")
	cfg.Database.ConnMaxLifetime = viper.GetInt("database.conn_max_lifetime")

	// Rating config
	cfg.Rating.PointsPerOrder = viper.GetInt("rating.points_per_order")
	cfg.Rating.BonusFast5Min = viper.GetInt("rating.bonus_fast_5min")
	cfg.Rating.BonusFast10Min = viper.GetInt("rating.bonus_fast_10min")
	cfg.Rating.Bonus50OrdersDay = viper.GetInt("rating.bonus_50_orders_day")
	cfg.Rating.Bonus200OrdersWeek = viper.GetInt("rating.bonus_200_orders_week")
	cfg.Rating.PenaltySlow30Min = viper.GetInt("rating.penalty_slow_30min")
	cfg.Rating.Penalty3CancelledDay = viper.GetInt("rating.penalty_3_cancelled_day")

	return cfg, nil
}

func getEnvOrDefault(key, viperValue, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	if viperValue != "" {
		return viperValue
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, viperValue, defaultValue int) int {
	if val := os.Getenv(key); val != "" {
		var intVal int
		if _, err := os.Stat(val); err == nil {
			return intVal
		}
	}
	if viperValue != 0 {
		return viperValue
	}
	return defaultValue
}

