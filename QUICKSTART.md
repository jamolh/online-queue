# 🚀 Быстрый старт - Online Queue

## Пошаговая инструкция по запуску

### Шаг 1: Создание Telegram бота

1. Откройте Telegram и найдите [@BotFather](https://t.me/BotFather)
2. Отправьте команду `/newbot`
3. Введите имя вашего бота (например: "My Warehouse Queue")
4. Введите username бота (например: "my_warehouse_queue_bot")
5. Скопируйте полученный токен (например: `123456789:ABCdefGHIjklMNOpqrsTUVwxyz`)

### Шаг 2: Настройка базы данных

#### Вариант A: Локальная PostgreSQL

```bash
# Установите PostgreSQL если еще не установлен
# macOS
brew install postgresql
brew services start postgresql

# Создайте базу данных
createdb online_queue
```

#### Вариант B: Docker PostgreSQL

```bash
docker run --name online-queue-db \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=online_queue \
  -p 5432:5432 \
  -d postgres:15-alpine
```

### Шаг 3: Настройка проекта

```bash
# 1. Перейдите в директорию проекта
cd /Users/jamolhojahon/go/src/github.com/jamolh/online-queue

# 2. Скопируйте пример конфигурации
cp .env.example .env

# 3. Откройте .env и укажите ваши данные
nano .env
```

Пример заполнения `.env`:

```env
# Вставьте токен из шага 1
TELEGRAM_BOT_TOKEN=123456789:ABCdefGHIjklMNOpqrsTUVwxyz

# Настройки базы данных
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=online_queue
DB_SSLMODE=disable

# Настройки приложения
APP_ENV=development
APP_PORT=8080
LOG_LEVEL=info
```

### Шаг 4: Установка зависимостей

```bash
# Скачать все необходимые библиотеки
go mod download
```

### Шаг 5: Запуск приложения

```bash
# Вариант 1: Через make
make run

# Вариант 2: Напрямую через go
go run ./cmd/queue-service/main.go

# Вариант 3: Собрать и запустить бинарник
make build
./bin/queue-service
```

Вы должны увидеть:

```
Starting Online Queue Service...
Database connection established
Running auto migrations...
Auto migrations completed successfully
Authorized on account your_bot_name
Bot started. Waiting for messages...
Online Queue Service started successfully!
Press Ctrl+C to stop...
```

### Шаг 6: Тестирование бота

1. Откройте Telegram
2. Найдите вашего бота по username
3. Нажмите "Start" или отправьте `/start`
4. Вы должны получить приветственное сообщение!

## 🎯 Первые шаги

### Для клиента:

```
/start              - Начало работы
/new_order          - Создать заказ
/my_orders          - Мои заказы
```

### Создание первого работника:

Сначала работник должен начать диалог с ботом:

```
/start
```

Затем администратор может повысить его через базу данных или код. Или вы можете создать работника программно:

```sql
-- Подключитесь к базе данных
psql online_queue

-- Обновите существующего пользователя до работника
UPDATE users 
SET role = 'worker', worker_pin = '1234' 
WHERE telegram_id = YOUR_TELEGRAM_ID;

-- Проверьте
SELECT id, telegram_id, first_name, role, worker_pin FROM users;
```

Теперь работник может авторизоваться:

```
/worker_login 1234
```

### Создание первого администратора:

```sql
-- Подключитесь к базе данных
psql online_queue

-- Сделайте пользователя администратором
UPDATE users 
SET role = 'admin', worker_pin = '0000' 
WHERE telegram_id = YOUR_TELEGRAM_ID;
```

Авторизация:

```
/worker_login 0000
```

## 🔧 Решение проблем

### Ошибка: "Failed to connect to database"

```bash
# Проверьте что PostgreSQL запущен
pg_isready

# Проверьте настройки в .env
cat .env

# Проверьте что база данных создана
psql -l | grep online_queue
```

### Ошибка: "Failed to create bot"

```bash
# Проверьте токен бота в .env
# Убедитесь что токен правильный и активный
```

### База данных не создается автоматически

```bash
# Создайте вручную
createdb online_queue

# Или через Docker
docker exec -it online-queue-db createdb -U postgres online_queue
```

## 🐳 Запуск через Docker

```bash
# 1. Убедитесь что .env заполнен
cat .env

# 2. Запустите все сервисы
docker-compose up -d

# 3. Посмотрите логи
docker-compose logs -f app

# 4. Остановите
docker-compose down
```

## 📊 Проверка работы

### Проверка базы данных:

```bash
# Подключитесь к базе
psql online_queue

# Посмотрите таблицы
\dt

# Посмотрите пользователей
SELECT * FROM users;

# Посмотрите заказы
SELECT * FROM orders;
```

### Проверка логов:

```bash
# Логи будут в консоли при запуске
# Вы должны видеть все действия:
# - Создание пользователей
# - Создание заказов
# - Изменение статусов
# - Отправку уведомлений
```

## 🎨 Развитие после запуска

1. **Добавьте работников** через команды администратора
2. **Создайте тестовые заказы** для проверки
3. **Проверьте уведомления** на всех этапах
4. **Посмотрите статистику** через `/analytics`
5. **Проверьте рейтинги** через `/rating day`

## 📚 Дополнительные ресурсы

- [БРД (Бизнес-требования)](BRD.md) - Полная документация проекта
- [README](README.md) - Общая информация о проекте
- [Makefile](Makefile) - Все доступные команды

## 💡 Полезные команды

```bash
# Остановить бота
Ctrl + C

# Пересобрать проект
make clean && make build

# Запустить тесты
make test

# Проверить код
make fmt
make lint

# Пересоздать базу данных
make db-reset

# Посмотреть логи Docker
make docker-logs
```

## ✅ Checklist запуска

- [ ] PostgreSQL установлен и запущен
- [ ] База данных `online_queue` создана
- [ ] Telegram бот создан через BotFather
- [ ] Файл `.env` создан и заполнен
- [ ] Токен бота указан в `.env`
- [ ] Зависимости установлены (`go mod download`)
- [ ] Проект запускается без ошибок
- [ ] Бот отвечает на `/start` в Telegram
- [ ] Создан хотя бы один работник
- [ ] Создан хотя бы один администратор

---

**Готово!** Ваш бот работает и готов к использованию! 🎉

Если возникли проблемы, проверьте логи или создайте issue в репозитории.

