# Premium Trading Client

Автоматизований клієнт для арбітражної торгівлі криптовалютами з підтримкою декількох бірж.

## 📋 Огляд

Premium Trading Client - це Go-додаток, який підключається до сервера арбітражних можливостей через WebSocket і автоматично виконує торгові операції на біржах Binance та Bybit. Клієнт забезпечує:

- ✅ **Безпеку**: API ключі зберігаються локально в зашифрованому вигляді
- ⚡ **Швидкість**: Пряме з'єднання з біржами, низька латентність
- 🛡️ **Risk Management**: Контроль розміру позицій, лімітів збитків
- 📊 **Статистика**: Повна історія трейдів і аналітика
- 🔄 **Автоматизація**: Повністю автоматичне виконання арбітражу

## 🎨 Доступні версії

### CLI Version (Command Line Interface)
Легкий консольний клієнт для серверів і досвідчених користувачів.

### 🆕 GUI Version (Graphical User Interface)
**Новинка!** Повнофункціональний графічний інтерфейс з Wails + React:
- 📊 Real-time Dashboard з статистикою
- 🔑 Візуальне управління біржами
- 📈 Графіки та історія трейдів
- ⚙️ Інтуїтивні налаштування
- 🌙 Сучасний dark theme

**📖 [GUI Documentation](GUI_README.md)** - Повна інструкція по GUI версії

## 🚀 Швидкий Старт

### Системні Вимоги

- **OS**: Windows 10+, Linux (Ubuntu 20.04+), macOS 11+
- **RAM**: Мінімум 256MB
- **Диск**: 100MB для програми + місце для історії трейдів
- **Інтернет**: Стабільне з'єднання (низька латентність важлива)

### Встановлення

1. **Завантажте клієнт** для вашої платформи:
   ```bash
   # Linux/macOS
   wget https://releases.example.com/premium-client-linux
   chmod +x premium-client-linux

   # Або скомпілюйте з вихідного коду
   git clone https://github.com/Omelya/crypto_opportunity_client.git
   cd crypto_opportunity_client
   go build -o premium-client ./cmd/client/
   ```

2. **Ініціалізуйте клієнт**:
   ```bash
   ./premium-client init
   ```

3. **Авторизуйтесь через Telegram**:
   ```bash
   ./premium-client login --telegram-id YOUR_TELEGRAM_ID
   ```

   Підтвердіть вхід у Telegram боті, введіть код який надішле бот.

4. **Додайте API ключі бірж**:
   ```bash
   # Binance
   ./premium-client exchange add \
     --name binance \
     --api-key YOUR_API_KEY \
     --secret YOUR_SECRET_KEY

   # Bybit
   ./premium-client exchange add \
     --name bybit \
     --api-key YOUR_API_KEY \
     --secret YOUR_SECRET_KEY
   ```

5. **Перевірте ключі**:
   ```bash
   ./premium-client exchange validate
   ```

6. **Запустіть бота**:
   ```bash
   ./premium-client start
   ```

## 📖 Команди CLI

### Ініціалізація та Авторизація

```bash
# Ініціалізація конфігурації
./premium-client init

# Вхід через Telegram
./premium-client login --telegram-id 123456789
```

### Управління Біржами

```bash
# Додати біржу
./premium-client exchange add --name binance --api-key KEY --secret SECRET

# Список бірж
./premium-client exchange list

# Перевірити API ключі
./premium-client exchange validate
./premium-client exchange validate --name binance

# Видалити біржу
./premium-client exchange remove --name binance
```

### Торгівля

```bash
# Запустити бота
./premium-client start

# Показати статус
./premium-client status
```

### Статистика

```bash
# Загальна статистика
./premium-client stats

# За період
./premium-client stats --period today
./premium-client stats --period week
./premium-client stats --period month

# Історія трейдів
./premium-client history --limit 20
```

### Конфігурація

```bash
# Показати конфігурацію
./premium-client config show

# Змінити параметр
./premium-client config set --key trading.max_position_size --value 2000
```

## ⚙️ Конфігурація

Конфігурація зберігається в `~/.crypto-client/client_config.yaml`:

```yaml
trading:
  enabled: true
  auto_execute: false  # ВАЖЛИВО: вимкнено за замовчуванням для безпеки
  max_position_size: 1000  # Максимальний розмір позиції (USD)
  max_daily_trades: 20     # Максимум трейдів на день
  max_daily_loss: 100      # Максимальний дозволений збиток (USD)
  min_profit_percent: 0.3  # Мінімальний прибуток для торгівлі (%)

risk:
  max_slippage: 0.5      # Максимальне проковзування (%)
  order_timeout: 30      # Таймаут ордеру (секунди)
  use_limit_orders: false # Використовувати лімітні ордери

exchanges:
  binance:
    enabled: true
    trading_fee: 0.1  # 0.1%
  bybit:
    enabled: true
    trading_fee: 0.1
```

## 🏭 Production Features

### Structured Logging

Клієнт використовує **zerolog** для structured logging з автоматичною ротацією:

- **Console output**: Кольорові логи для розробки
- **File output**: JSON логи для production (`logs/premium-client.log`)
- **Auto-rotation**: Максимум 100MB на файл, зберігає 3 бекапи
- **Retention**: 28 днів
- **Compression**: Автоматичне стиснення старих логів

Налаштування рівня логування:
```bash
export LOG_LEVEL=debug  # debug, info, warn, error
./premium-client start
```

### API Retry Logic

Всі критичні API операції мають **exponential backoff retry**:
- **Max attempts**: 3
- **Base delay**: 1 секунда
- **Max delay**: 10 секунд
- **Backoff**: 1s → 2s → 4s

Застосовано до:
- `GetBalance()` - отримання балансів
- `PlaceOrder()` - розміщення ордерів
- `GetOrder()` - перевірка статусу ордерів

### Graceful Shutdown

При отриманні SIGTERM/SIGINT:
1. Припиняє прийом нових трейдів
2. Коректно закриває WebSocket
3. Закриває з'єднання з базою даних
4. Timeout: 30 секунд (форсований вихід якщо перевищено)

```bash
# Graceful shutdown
kill -TERM <pid>

# Or Ctrl+C
```

### Error Handling

- **Partial fills**: Приймає частково виконані ордери при таймауті
- **Stuck trades**: Автоматичне виявлення "застряглих" трейдів (buy filled, sell failed)
- **Symbol parsing**: Покращений парсинг для всіх торгових пар

## 🔐 Безпека

### Зберігання API Ключів

Клієнт використовує **OS Keyring** для безпечного зберігання API ключів:
- **Windows**: Windows Credential Manager
- **macOS**: Keychain
- **Linux**: Secret Service API (GNOME Keyring, KWallet)

Якщо OS keyring недоступний, використовується **AES-256-GCM** шифрування в файлі.

### JWT Secret

**⚠️ ВАЖЛИВО для Production:**

Встановіть безпечний JWT secret через змінну середовища:

```bash
# Generate secure secret
openssl rand -base64 32

# Set environment variable
export JWT_SECRET_KEY=<your-generated-secret>
```

Використовуйте `.env` файл (скопіюйте з `.env.example`).

### Важливо ⚠️

1. **API ключі НІКОЛИ не надсилаються на сервер**
2. Всі торгові операції виконуються **безпосередньо з клієнта на біржі**
3. Сервер надсилає **тільки арбітражні можливості**
4. Користувач має **повний контроль** над своїми коштами

### Налаштування API Ключів на Біржах

#### Binance:
1. Увійдіть в Binance → API Management
2. Створіть новий API ключ
3. Увімкніть **тільки "Enable Spot Trading"**
4. **НЕ** вмикайте "Enable Withdrawals"
5. Додайте IP whitelist (рекомендовано)

#### Bybit:
1. Увійдіть в Bybit → API Management
2. Створіть API ключ
3. Увімкніть **тільки "Trade"** permissions
4. **НЕ** вмикайте "Withdraw"
5. Встановіть IP whitelist (рекомендовано)

## 📊 Моніторинг та Статистика

### Структура Бази Даних

Клієнт зберігає історію трейдів у локальній SQLite базі (`~/.crypto-client/trades.db`):

- Всі виконані трейди
- Деталі ордерів (buy/sell)
- Фактичний прибуток і час виконання
- Статус (completed, failed)

### Приклад Статистики

```
📊 Trading Statistics (all)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Total Trades:      150
Successful:        142 (94.7%)
Failed:            8
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Net Profit:        $1,245.67
Average Profit:    $8.77
Best Trade:        $45.20
Worst Trade:       $-12.30
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

## 🏗️ Архітектура

```
Premium Client
├── Auth Module          → JWT, Telegram auth, secure storage
├── WebSocket Client     → Real-time connection to server
├── Exchange Clients     → Binance, Bybit APIs
├── Trading Bot          → Core engine
│   ├── Executor         → Order placement & management
│   ├── Risk Manager     → Position limits, loss control
│   └── Position Manager → Track open positions
└── Storage              → SQLite, trade history, stats
```

## 🔄 Як Це Працює

1. **З'єднання**: Клієнт підключається до сервера через WebSocket
2. **Авторизація**: JWT токен для аутентифікації
3. **Отримання можливостей**: Сервер надсилає арбітражні можливості
4. **Валідація**: Risk manager перевіряє можливість
5. **Виконання**:
   - Купівля на першій біржі (MARKET order)
   - Очікування виконання (timeout 30s)
   - Продаж на другій біржі (MARKET order)
   - Очікування виконання
6. **Результат**: Відправка результату на сервер + збереження локально

## 🛠️ Розробка

### Структура Проекту

```
crypto_opportunity_client/
├── cmd/client/              # CLI application
│   └── main.go
├── internal/
│   ├── auth/                # Authentication
│   │   ├── jwt_manager.go
│   │   ├── token_store.go
│   │   └── telegram_auth.go
│   ├── config/              # Configuration management
│   │   ├── config.go
│   │   └── exchange_keys.go
│   ├── exchange/            # Exchange integrations
│   │   ├── interface.go
│   │   ├── binance_client.go
│   │   ├── bybit_client.go
│   │   └── validator.go
│   ├── models/              # Data models
│   │   └── types.go
│   ├── storage/             # Database & persistence
│   │   ├── database.go
│   │   ├── trade_history.go
│   │   └── statistics.go
│   ├── trading/             # Trading logic
│   │   ├── bot.go
│   │   ├── executor.go
│   │   ├── risk_manager.go
│   │   └── position_manager.go
│   └── websocket/           # WebSocket client
│       ├── client.go
│       ├── handler.go
│       ├── reconnect.go
│       └── heartbeat.go
├── configs/
│   └── client_config.yaml   # Default configuration
├── go.mod
└── README.md
```

### Збірка

```bash
# Розробка
go run ./cmd/client/

# Production build
go build -o premium-client ./cmd/client/

# Cross-compilation
GOOS=linux GOARCH=amd64 go build -o premium-client-linux ./cmd/client/
GOOS=windows GOARCH=amd64 go build -o premium-client.exe ./cmd/client/
GOOS=darwin GOARCH=amd64 go build -o premium-client-macos ./cmd/client/
```

### Залежності

```
github.com/gorilla/websocket     # WebSocket
github.com/spf13/viper           # Configuration
github.com/99designs/keyring     # Secure key storage
github.com/urfave/cli/v2         # CLI framework
gorm.io/gorm                     # ORM
gorm.io/driver/sqlite            # SQLite driver
github.com/adshao/go-binance/v2  # Binance API
github.com/hirokisan/bybit/v2    # Bybit API
github.com/golang-jwt/jwt/v5     # JWT
```

## 🚀 Production Deployment

Для розгортання в production середовищі, ознайомтесь з детальною інструкцією:

📖 **[PRODUCTION_GUIDE.md](./PRODUCTION_GUIDE.md)**

Основні кроки:

1. **Налаштування середовища**:
   ```bash
   # Скопіюйте приклад конфігурації
   cp .env.example .env

   # Згенеруйте безпечний JWT secret
   openssl rand -base64 32

   # Встановіть в .env
   JWT_SECRET_KEY=<your-generated-secret>
   LOG_LEVEL=info
   ```

2. **Systemd service** (Linux):
   ```bash
   sudo cp premium-client.service /etc/systemd/system/
   sudo systemctl enable premium-client
   sudo systemctl start premium-client
   ```

3. **Моніторинг**:
   - Логи: `journalctl -u premium-client -f`
   - Файлові логи: `tail -f logs/premium-client.log`
   - Статус: `systemctl status premium-client`

4. **Бекапи**:
   - База даних: `sqlite3 data/trades.db ".backup backup.db"`
   - Автоматичні щоденні бекапи (cron)

Детальніше про:
- Graceful shutdown (30s timeout)
- Log rotation (100MB, 3 backups, 28 days)
- Security best practices
- Monitoring and alerting
- Troubleshooting

## ❓ FAQ

**Q: Чи безпечно зберігати API ключі локально?**
A: Так, ключі зберігаються в OS keyring або зашифровані AES-256-GCM. Це набагато безпечніше, ніж надсилати їх на сервер.

**Q: Чому auto_execute вимкнено за замовчуванням?**
A: Для безпеки. Спочатку протестуйте бота, перегляньте можливості, і тільки потім увімкніть автоматичне виконання.

**Q: Які комісії стягуються?**
A: Тільки комісії бірж (зазвичай 0.1% на Binance/Bybit). Клієнт не стягує додаткових комісій.

**Q: Що робити якщо трейд провалився?**
A: Перевірте логи, баланси на біржах, API ключі. Більшість помилок пов'язані з недостатнім балансом або невалідними ключами.

**Q: Скільки потрібно капіталу для старту?**
A: Рекомендується мінімум $500-1000 на кожній біржі для ефективної торгівлі.

## 📞 Підтримка

- **Issues**: https://github.com/Omelya/crypto_opportunity_client/issues
- **Documentation**: https://docs.yourserver.com
- **Telegram**: @your_support_bot

## 📄 Ліцензія

MIT License

## ⚠️ Disclaimer

Торгівля криптовалютами несе ризики. Використовуйте цей софт на свій ризик. Автор не несе відповідальності за будь-які збитки.

---

**Створено з ❤️ для Premium Trading Community**
