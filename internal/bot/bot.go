package bot

import (
	"log"

	"github.com/jamolh/online-queue/internal/bot/handlers"
	"github.com/jamolh/online-queue/internal/bot/middleware"
	"github.com/jamolh/online-queue/internal/config"
	"github.com/jamolh/online-queue/internal/services"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	api      *tgbotapi.BotAPI
	handlers *handlers.Handlers
	mw       *middleware.Middleware
}

func New(cfg *config.Config, userService *services.UserService, orderService *services.OrderService,
	analyticsService *services.AnalyticsService, notificationService *services.NotificationService) (*Bot, error) {

	api, err := tgbotapi.NewBotAPI(cfg.Telegram.BotToken)
	if err != nil {
		return nil, err
	}

	api.Debug = cfg.App.Env == "development"
	log.Printf("Authorized on account %s", api.Self.UserName)

	// Создаем middleware
	mw := middleware.NewMiddleware(userService)

	// Создаем обработчики
	h := handlers.NewHandlers(api, userService, orderService, analyticsService, notificationService)

	return &Bot{
		api:      api,
		handlers: h,
		mw:       mw,
	}, nil
}

func (b *Bot) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	log.Println("Bot started. Waiting for messages...")

	for update := range updates {
		if update.Message == nil {
			continue
		}

		// Применяем middleware для получения/создания пользователя
		user, err := b.mw.GetOrCreateUser(update.Message)
		if err != nil {
			log.Printf("Error in middleware: %v", err)
			continue
		}

		// Создаем контекст пользователя
		userCtx := b.handlers.GetUserContextPublic(update.Message.From.ID, user)

		// Обрабатываем команды
		b.handleMessage(update.Message, userCtx)
	}
}

func (b *Bot) handleMessage(message *tgbotapi.Message, user *handlers.UserContext) {
	if message.IsCommand() {
		b.handleCommand(message, user)
		return
	}

	// Обработка текстовых сообщений (для состояний)
	b.handlers.HandleText(message, user)
}

func (b *Bot) handleCommand(message *tgbotapi.Message, user *handlers.UserContext) {
	switch message.Command() {
	case "start":
		b.handlers.HandleStart(message, user)
	case "help":
		b.handlers.HandleHelp(message, user)
	case "menu":
		b.handlers.HandleMenu(message, user)

	// Команды клиента
	case "new_order":
		b.handlers.HandleNewOrder(message, user)
	case "my_orders":
		b.handlers.HandleMyOrders(message, user)
	case "status":
		b.handlers.HandleStatus(message, user)
	case "cancel":
		b.handlers.HandleCancelOrder(message, user)

	// Команды работника
	case "worker_login":
		b.handlers.HandleWorkerLogin(message, user)
	case "orders_queue":
		b.handlers.HandleOrdersQueue(message, user)
	case "queue_all":
		b.handlers.HandleAllActiveOrders(message, user)
	case "process":
		b.handlers.HandleProcessOrder(message, user)
	case "ready":
		b.handlers.HandleMarkReady(message, user)
	case "complete":
		b.handlers.HandleCompleteOrder(message, user)
	case "my_stats":
		b.handlers.HandleMyStats(message, user)
	case "my_current":
		b.handlers.HandleMyCurrentOrders(message, user)

	// Команды администратора
	case "add_worker":
		b.handlers.HandleAddWorker(message, user)
	case "remove_worker":
		b.handlers.HandleRemoveWorker(message, user)
	case "list_workers":
		b.handlers.HandleListWorkers(message, user)
	case "rating":
		b.handlers.HandleRating(message, user)
	case "worker_stats":
		b.handlers.HandleWorkerStats(message, user)
	case "analytics":
		b.handlers.HandleAnalytics(message, user)

	default:
		b.handlers.HandleUnknownCommand(message, user)
	}
}

func (b *Bot) Stop() {
	b.api.StopReceivingUpdates()
	log.Println("Bot stopped")
}

