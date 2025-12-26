package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jamolh/online-queue/internal/bot"
	"github.com/jamolh/online-queue/internal/config"
	"github.com/jamolh/online-queue/internal/database"
	"github.com/jamolh/online-queue/internal/services"
)

func main() {
	log.Println("Starting Online Queue Service...")

	// Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Подключение к базе данных
	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Проверка соединения
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Выполнение миграций
	if err := db.AutoMigrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Инициализация Telegram Bot API (нужен для NotificationService)
	botAPI, err := tgbotapi.NewBotAPI(cfg.Telegram.BotToken)
	if err != nil {
		log.Fatalf("Failed to create bot API: %v", err)
	}

	// Инициализация сервисов
	userService := services.NewUserService(db.DB)
	orderService := services.NewOrderService(db.DB)
	analyticsService := services.NewAnalyticsService(db.DB, cfg.Rating)
	notificationService := services.NewNotificationService(db.DB, botAPI)

	// Инициализация бота
	telegramBot, err := bot.New(cfg, userService, orderService, analyticsService, notificationService)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	// Запуск бота в отдельной горутине
	go telegramBot.Start()

	log.Println("Online Queue Service started successfully!")
	log.Println("Press Ctrl+C to stop...")

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down...")
	telegramBot.Stop()
	log.Println("Service stopped gracefully")
}
