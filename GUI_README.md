# Premium Trading Client - GUI Version

Графічний інтерфейс для Premium Trading Client, створений з Wails + React.

## 🎨 Особливості GUI

- 📊 **Dashboard** - Реал-тайм статистика та контроль бота
- 🔑 **Exchange Management** - Зручне управління API ключами бірж
- 📈 **Trade History** - Візуалізація історії трейдів
- ⚙️ **Settings** - Інтуїтивне налаштування параметрів торгівлі
- 🌙 **Dark Theme** - Сучасний темний інтерфейс
- 🚀 **Native Performance** - Швидкість нативного додатку

## 📦 Встановлення

### Вимоги

- Go 1.21+
- Node.js 18+
- Wails CLI v2.11.0+

**Для Windows:**
- WebView2 (зазвичай вже встановлений в Windows 10/11)

**Для macOS:**
- Xcode Command Line Tools

**Для Linux:**
- `gtk3`, `webkit2gtk`

### Встановлення залежностей

```bash
# Встановлення Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Встановлення всіх залежностей
make install-deps
```

## 🏗️ Розробка

### Запуск в режимі розробки

```bash
make dev
```

Це запустить:
- Wails в dev режимі з гарячим перезавантаженням
- React dev сервер на http://localhost:5173
- Go backend з автоматичним перезапуском

### Структура проекту

```
crypto_opportunity_client/
├── cmd/
│   ├── client/         # CLI версія
│   └── gui/           # GUI версія (Wails entry point)
├── internal/
│   ├── app/           # Wails Go API
│   ├── auth/          # Авторизація
│   ├── config/        # Конфігурація
│   ├── exchange/      # Клієнти бірж
│   ├── models/        # Моделі даних
│   ├── storage/       # База даних
│   ├── trading/       # Торгова логіка
│   └── websocket/     # WebSocket клієнт
├── frontend/          # React додаток
│   ├── src/
│   │   ├── components/    # UI компоненти
│   │   ├── pages/         # Сторінки
│   │   ├── types/         # TypeScript типи
│   │   └── wailsjs/       # Wails біндінги
│   ├── package.json
│   └── vite.config.ts
├── wails.json         # Wails конфігурація
└── Makefile          # Build команди
```

## 🔨 Збірка

### Збірка для поточної платформи

```bash
make build-gui
```

Виконуваний файл буде в `build/bin/`

### Збірка для конкретної платформи

```bash
# Windows
make build-windows

# macOS (Universal binary)
make build-macos

# Linux
make build-linux
```

### Збірка для всіх платформ

```bash
make build-all
```

**Примітка:** Для кросс-компіляції потрібні відповідні інструменти:
- Windows → Linux/Mac: Складно, краще збирати на цільовій платформі
- macOS → Windows/Linux: Потрібен Xcode для macOS build
- Linux → macOS: Неможливо без macOS

### Налаштування збірки

Редагуйте `wails.json` для зміни:
- Назви додатку
- Іконки
- Версії
- Build параметрів

## 🚀 Використання

### Перший запуск

1. **Запустіть додаток**
   ```bash
   ./premium-trading-client  # Linux/macOS
   # або
   premium-trading-client.exe  # Windows
   ```

2. **Ініціалізація**
   - При першому запуску натисніть "Initialize Configuration"
   - Або пропустіть, якщо вже є конфігурація CLI

3. **Авторизація**
   - Введіть свій Telegram ID
   - Отримайте код в Telegram боті
   - Введіть код для підтвердження

4. **Налаштування бірж**
   - Перейдіть в розділ "Exchanges"
   - Додайте API ключі для Binance/Bybit
   - Натисніть "Validate" для перевірки

5. **Запуск бота**
   - Поверніться на Dashboard
   - Натисніть "Start Bot"
   - Спостерігайте за торгівлею в реал-таймі

### Dashboard

**Bot Control:**
- 🟢 Green dot = бот працює
- 🔴 Grey dot = бот зупинений
- Start/Stop кнопки для управління

**Statistics Cards:**
- Total Trades - загальна кількість трейдів
- Win Rate - відсоток успішних трейдів
- Net Profit - загальний прибуток
- Avg Profit - середній прибуток

**Exchange Balances:**
- Автоматичне оновлення балансів
- Показує всі активи з ненульовим балансом

### Exchange Management

**Додавання біржі:**
1. Натисніть "+ Add Exchange"
2. Оберіть біржу (Binance/Bybit)
3. Введіть API Key і Secret
4. Натисніть "Add Exchange"

**Валідація:**
- Натисніть "Validate" для перевірки ключів
- Зелене повідомлення = ключі валідні
- Червоне повідомлення = помилка

### Settings

Налаштування торгівлі:
- **Max Position Size** - максимальний розмір позиції (USD)
- **Max Daily Trades** - ліміт трейдів на день
- **Max Daily Loss** - максимальний дозволений збиток
- **Min Profit Percent** - мінімальний прибуток для торгівлі
- **Auto Execute** - автоматичне виконання трейдів

⚠️ **Увага:** Вмикайте Auto Execute тільки після тестування!

### Trade History

- Перегляд останніх трейдів
- Фільтр по кількості (10/20/50/100)
- Деталі кожного трейду:
  - Торгова пара
  - Ціни купівлі/продажу
  - Біржі
  - Прибуток
  - Час виконання
  - Статус

## 🔐 Безпека

### API Ключі

- Ключі зберігаються **локально** в OS Keyring
- Windows: Credential Manager
- macOS: Keychain
- Linux: Secret Service (GNOME Keyring/KWallet)

### JWT Token

- Токен авторизації також в Keyring
- Автоматичне видалення при logout

### Рекомендації

1. **Не давайте withdraw дозволи** API ключам
2. **Використовуйте IP whitelist** на біржах
3. **Почніть з малих сум** для тестування
4. **Регулярно перевіряйте** налаштування

## 🐛 Troubleshooting

### Windows

**Проблема:** "WebView2 not found"
**Рішення:** Встановіть [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)

### macOS

**Проблема:** "Cannot be opened because the developer cannot be verified"
**Рішення:**
```bash
xattr -cr Premium\ Trading\ Client.app
```

### Linux

**Проблема:** "Cannot open display"
**Рішення:** Встановіть необхідні бібліотеки:
```bash
# Debian/Ubuntu
sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev

# Fedora
sudo dnf install gtk3-devel webkit2gtk4.0-devel

# Arch
sudo pacman -S gtk3 webkit2gtk
```

### Загальні проблеми

**Проблема:** "Configuration not found"
**Рішення:** Натисніть "Initialize Configuration" або запустіть CLI `premium-client init`

**Проблема:** "Not authenticated"
**Рішення:** Пройдіть авторизацію через Login екран

**Проблема:** "Failed to connect to server"
**Рішення:**
- Перевірте інтернет з'єднання
- Перевірте SERVER_URL в конфігурації
- Перевірте що сервер доступний

## 📝 Логи

GUI версія створює логи в:
- Windows: `%APPDATA%\premium-trading-client\logs\`
- macOS: `~/Library/Logs/premium-trading-client/`
- Linux: `~/.local/share/premium-trading-client/logs/`

Файл логів: `premium-client-gui.log`

## 🔄 Оновлення

### Перевірка версії

Поточна версія відображається в sidebar внизу.

### Оновлення додатку

1. Завантажте нову версію
2. Зупиніть бота
3. Закрийте додаток
4. Замініть виконуваний файл
5. Запустіть знову

Ваші налаштування та дані збережуться.

## 🤝 Підтримка

- **Issues**: https://github.com/Omelya/crypto_opportunity_client/issues
- **Telegram**: @your_support_bot
- **Email**: support@example.com

## 📄 Ліцензія

MIT License - дивіться [LICENSE](LICENSE)

---

**Створено з ❤️ за допомогою Wails + React**
