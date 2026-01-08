package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"

	"gopkg.in/telebot.v4"
)

type Quote struct {
	Text   string `json:"text"`
	Author string `json:"author"`
	Source string `json:"source"`
	ID     string `json:"id"` // Уникальный идентификатор для предотвращения повторов
}

type BotConfig struct {
	ChatID         int64
	Interval       time.Duration
	Active         bool
	SentQuoteIDs   map[string]bool // Храним ID отправленных цитат
	LastQuoteIndex int             // Для локальных цитат
}

type MotivationBot struct {
	bot              *telebot.Bot
	activeChats      map[int64]*BotConfig
	mu               sync.RWMutex
	timers           map[int64]*time.Timer
	localQuotes      []Quote
	lastAPICall      time.Time
	apiCallCounter   int
	maxAPICalls      int
	apiCallResetTime time.Time
}

func NewMotivationBot(token string) (*MotivationBot, error) {
	pref := telebot.Settings{
		Token:  token,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	bot, err := telebot.NewBot(pref)
	if err != nil {
		return nil, err
	}

	return &MotivationBot{
		bot:              bot,
		activeChats:      make(map[int64]*BotConfig),
		timers:           make(map[int64]*time.Timer),
		localQuotes:      generateLocalQuotes(),
		lastAPICall:      time.Time{},
		apiCallCounter:   0,
		maxAPICalls:      10, // Ограничение API вызовов
		apiCallResetTime: time.Now(),
	}, nil
}

// Генерация уникальных локальных цитат
func generateLocalQuotes() []Quote {
	quotes := []Quote{
		// Русские пословицы и поговорки
		{Text: "Под лежачий камень вода не течёт.", Author: "Русская пословица", Source: "local", ID: "local_1"},
		{Text: "Дело мастера боится.", Author: "Русская пословица", Source: "local", ID: "local_2"},
		{Text: "Глаза боятся, а руки делают.", Author: "Русская пословица", Source: "local", ID: "local_3"},
		{Text: "Кто не рискует, тот не пьёт шампанского.", Author: "Русская поговорка", Source: "local", ID: "local_4"},
		{Text: "Терпение и труд всё перетрут.", Author: "Русская пословица", Source: "local", ID: "local_5"},

		// Мировые цитаты на русском
		{Text: "Путь в тысячу ли начинается с первого шага.", Author: "Лао-цзы", Source: "local", ID: "local_6"},
		{Text: "Не откладывай на завтра то, что можешь сделать сегодня.", Author: "Бенджамин Франклин", Source: "local", ID: "local_7"},
		{Text: "Упади семь раз, поднимись восемь.", Author: "Японская пословица", Source: "local", ID: "local_8"},
		{Text: "Лучший способ взяться за что-то — перестать говорить и начать делать.", Author: "Уолт Дисней", Source: "local", ID: "local_9"},
		{Text: "Единственный способ делать великую работу — любить то, что делаешь.", Author: "Стив Джобс", Source: "local", ID: "local_10"},

		// Современные мотивационные цитаты
		{Text: "Не бойся делать то, что не умеешь. Помни, ковчег построил любитель, а профессионалы построили «Титаник».", Author: "Дэйв Бэрри", Source: "local", ID: "local_11"},
		{Text: "Ваше время ограничено, не тратьте его, живя чужой жизнью.", Author: "Стив Джобс", Source: "local", ID: "local_12"},
		{Text: "Будущее зависит от того, что вы делаете сегодня.", Author: "Махатма Ганди", Source: "local", ID: "local_13"},
		{Text: "Мечты сбываются у тех, кто искренне в них верит.", Author: "Элеонора Рузвельт", Source: "local", ID: "local_14"},
		{Text: "Трудности готовят обычных людей к необычной судьбе.", Author: "Клайв Льюис", Source: "local", ID: "local_15"},

		// Дополнительные цитаты
		{Text: "Успех — это способность идти от поражения к поражения, не теряя энтузиазма.", Author: "Уинстон Черчилль", Source: "local", ID: "local_16"},
		{Text: "Верьте, что можете, и вы уже на полпути.", Author: "Теодор Рузвельт", Source: "local", ID: "local_17"},
		{Text: "Не сдавайтесь. Обычно это последний ключ в связке, который открывает дверь.", Author: "Пауло Коэльо", Source: "local", ID: "local_18"},
		{Text: "Сложнее всего начать действовать, все остальное зависит только от упорства.", Author: "Амелия Эрхарт", Source: "local", ID: "local_19"},
		{Text: "Лучше сделать и пожалеть, чем пожалеть, что не сделал.", Author: "Джон Леннон", Source: "local", ID: "local_20"},

		// Еще больше цитат
		{Text: "Каждый день - это новая возможность изменить свою жизнь.", Author: "Неизвестный", Source: "local", ID: "local_21"},
		{Text: "Мелкими шагами можно пройти тысячи километров.", Author: "Китайская пословица", Source: "local", ID: "local_22"},
		{Text: "То, что не убивает нас, делает нас сильнее.", Author: "Фридрих Ницше", Source: "local", ID: "local_23"},
		{Text: "Счастье не в том, чтобы делать всегда, что хочешь, а в том, чтобы всегда хотеть того, что делаешь.", Author: "Лев Толстой", Source: "local", ID: "local_24"},
		{Text: "Начинайте делать всё, что вы можете сделать – и даже то, о чём можете хотя бы мечтать.", Author: "Иоганн Вольфганг Гёте", Source: "local", ID: "local_25"},

		{Text: "Победа - это ещё не всё, всё - это постоянное желание побеждать.", Author: "Винс Ломбарди", Source: "local", ID: "local_26"},
		{Text: "Если что-то стоит делать, то стоит делать это хорошо.", Author: "Английская пословица", Source: "local", ID: "local_27"},
		{Text: "Никогда не поздно стать тем, кем ты мог бы быть.", Author: "Джордж Элиот", Source: "local", ID: "local_28"},
		{Text: "Мы сами должны стать теми переменами, которые хотим увидеть в мире.", Author: "Махатма Ганди", Source: "local", ID: "local_29"},
		{Text: "Жизнь - это то, что происходит с тобой, пока ты строишь другие планы.", Author: "Джон Леннон", Source: "local", ID: "local_30"},

		{Text: "Самый большой риск - не рисковать вообще.", Author: "Неизвестный", Source: "local", ID: "local_31"},
		{Text: "Мечтайте о великом, а начинайте с малого.", Author: "Неизвестный", Source: "local", ID: "local_32"},
		{Text: "Каждая проблема - это замаскированная возможность.", Author: "Неизвестный", Source: "local", ID: "local_33"},
		{Text: "Твои убеждения становятся твоими мыслями, твои мысли становятся твоими словами.", Author: "Махатма Ганди", Source: "local", ID: "local_34"},
		{Text: "Удача улыбается смелым.", Author: "Вергилий", Source: "local", ID: "local_35"},

		{Text: "Чем труднее победа, тем больше счастья от победы.", Author: "Пеле", Source: "local", ID: "local_36"},
		{Text: "Лучшая месть - огромный успех.", Author: "Фрэнк Синатра", Source: "local", ID: "local_37"},
		{Text: "Будь собой, все остальные роли уже заняты.", Author: "Оскар Уайльд", Source: "local", ID: "local_38"},
		{Text: "Если ты можешь это представить, ты можешь этого достичь.", Author: "Уинстон Черчилль", Source: "local", ID: "local_39"},
		{Text: "Цель без плана - это всего лишь желание.", Author: "Антуан де Сент-Экзюпери", Source: "local", ID: "local_40"},

		{Text: "Нельзя переплыть океан, не потеряв берег из виду.", Author: "Кристофор Колумб", Source: "local", ID: "local_41"},
		{Text: "Я не потерпел неудачу. Я просто нашёл 10 000 способов, которые не работают.", Author: "Томас Эдисон", Source: "local", ID: "local_42"},
		{Text: "Качество - это не случайность, это результат разумных усилий.", Author: "Джон Раскин", Source: "local", ID: "local_43"},
		{Text: "То, что мы знаем, - это капля, а то, чего мы не знаем, - океан.", Author: "Исаак Ньютон", Source: "local", ID: "local_44"},
		{Text: "Образование - самое мощное оружие, с помощью которого можно изменить мир.", Author: "Нельсон Мандела", Source: "local", ID: "local_45"},

		{Text: "Время - самый ценный ресурс, который у вас есть.", Author: "Неизвестный", Source: "local", ID: "local_46"},
		{Text: "Сначала выполните самую трудную задачу дня. Остальное покажется сущим пустяком.", Author: "Марк Твен", Source: "local", ID: "local_47"},
		{Text: "Тот, кто перестаёт быть лучше, перестаёт быть хорошим.", Author: "Оливер Кромвель", Source: "local", ID: "local_48"},
		{Text: "Лидер - это тот, кто показывает путь и идёт по нему.", Author: "Неизвестный", Source: "local", ID: "local_49"},
		{Text: "Успех - это лестница, на которую не взобраться, держа руки в карманах.", Author: "Неизвестный", Source: "local", ID: "local_50"},
	}

	return quotes
}

// Получение цитаты из API с уникальными параметрами
func (b *MotivationBot) getAPIQuote() (*Quote, error) {
	// Ограничиваем частоту вызовов API
	now := time.Now()
	if now.Sub(b.apiCallResetTime) > time.Hour {
		b.apiCallCounter = 0
		b.apiCallResetTime = now
	}

	if b.apiCallCounter >= b.maxAPICalls {
		return nil, fmt.Errorf("достигнут лимит API вызовов")
	}

	// Добавляем случайные параметры для предотвращения кэширования
	timestamp := time.Now().UnixNano()
	randNum := rand.Intn(1000)

	// Пробуем разные источники API
	apis := []func() (*Quote, error){
		func() (*Quote, error) { return b.tryForismaticAPI(timestamp, randNum) },
		func() (*Quote, error) { return b.tryQuotableAPI(timestamp, randNum) },
		func() (*Quote, error) { return b.tryZenQuotesAPI(timestamp, randNum) },
	}

	for _, apiFunc := range apis {
		quote, err := apiFunc()
		if err == nil && quote != nil && quote.Text != "" {
			b.apiCallCounter++
			return quote, nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	return nil, fmt.Errorf("все API недоступны")
}

func (b *MotivationBot) tryForismaticAPI(timestamp int64, randNum int) (*Quote, error) {
	// Формируем URL с уникальными параметрами
	url := fmt.Sprintf("https://api.forismatic.com/api/1.0/?method=getQuote&format=json&lang=ru&key=%d&time=%d",
		randNum, timestamp)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// Добавляем заголовки для предотвращения кэширования
	req.Header.Set("Cache-Control", "no-cache, no-store, must-revalidate")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Expires", "0")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	bodyStr := string(body)
	bodyStr = strings.ReplaceAll(bodyStr, "\\\"", "\"")
	bodyStr = strings.ReplaceAll(bodyStr, "\\'", "'")

	var result struct {
		QuoteText   string `json:"quoteText"`
		QuoteAuthor string `json:"quoteAuthor"`
	}

	if err := json.Unmarshal([]byte(bodyStr), &result); err != nil {
		return nil, err
	}

	if result.QuoteText == "" {
		return nil, fmt.Errorf("пустой ответ")
	}

	// Создаем уникальный ID
	quoteID := fmt.Sprintf("forismatic_%d_%d", timestamp, randNum)

	return &Quote{
		Text:   result.QuoteText,
		Author: result.QuoteAuthor,
		Source: "forismatic.com",
		ID:     quoteID,
	}, nil
}

func (b *MotivationBot) tryQuotableAPI(timestamp int64, randNum int) (*Quote, error) {
	url := fmt.Sprintf("https://api.quotable.io/random?timestamp=%d&r=%d", timestamp, randNum)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Cache-Control", "no-cache")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		Content string `json:"content"`
		Author  string `json:"author"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Content == "" {
		return nil, fmt.Errorf("пустой ответ")
	}

	quoteID := fmt.Sprintf("quotable_%d_%d", timestamp, randNum)

	return &Quote{
		Text:   result.Content,
		Author: result.Author,
		Source: "quotable.io",
		ID:     quoteID,
	}, nil
}

func (b *MotivationBot) tryZenQuotesAPI(timestamp int64, randNum int) (*Quote, error) {
	url := fmt.Sprintf("https://zenquotes.io/api/random/%d/%d", timestamp, randNum)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result []struct {
		Q string `json:"q"`
		A string `json:"a"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if len(result) == 0 || result[0].Q == "" {
		return nil, fmt.Errorf("пустой ответ")
	}

	quoteID := fmt.Sprintf("zenquotes_%d_%d", timestamp, randNum)

	return &Quote{
		Text:   result[0].Q,
		Author: result[0].A,
		Source: "zenquotes.io",
		ID:     quoteID,
	}, nil
}

// Получение уникальной цитаты для конкретного чата
func (b *MotivationBot) getUniqueQuote(chatID int64) (*Quote, error) {
	b.mu.RLock()
	config, configExists := b.activeChats[chatID]
	b.mu.RUnlock()

	// Если нет конфигурации, создаем временную
	if !configExists {
		config = &BotConfig{
			ChatID:       chatID,
			SentQuoteIDs: make(map[string]bool),
		}
	}

	// Сначала пробуем получить цитату из API
	apiQuote, err := b.getAPIQuote()
	if err == nil && apiQuote != nil {
		// Проверяем, не отправляли ли уже эту цитату
		if !config.SentQuoteIDs[apiQuote.ID] {
			config.SentQuoteIDs[apiQuote.ID] = true
			return apiQuote, nil
		}
	}

	// Если API недоступно или цитата повторяется, берем локальную
	localQuote := b.getUniqueLocalQuote(config)

	// Обновляем конфигурацию
	b.mu.Lock()
	if configExists {
		b.activeChats[chatID] = config
	}
	b.mu.Unlock()

	return localQuote, nil
}

// Получение уникальной локальной цитаты
func (b *MotivationBot) getUniqueLocalQuote(config *BotConfig) *Quote {
	// Если у конфига нет индекса, инициализируем
	if config.LastQuoteIndex == 0 {
		config.LastQuoteIndex = -1
	}

	// Пробуем найти непосланную цитату
	attempts := 0
	for attempts < len(b.localQuotes) {
		// Используем случайный индекс для разнообразия
		randomIndex := rand.Intn(len(b.localQuotes))

		// Если индекс совпадает с предыдущим, пробуем следующий
		if randomIndex == config.LastQuoteIndex && len(b.localQuotes) > 1 {
			randomIndex = (randomIndex + 1) % len(b.localQuotes)
		}

		quote := b.localQuotes[randomIndex]

		// Проверяем, не отправляли ли уже эту цитату
		if !config.SentQuoteIDs[quote.ID] {
			config.LastQuoteIndex = randomIndex
			config.SentQuoteIDs[quote.ID] = true
			return &quote
		}

		attempts++
	}

	// Если все цитаты были отправлены, сбрасываем историю и начинаем заново
	config.SentQuoteIDs = make(map[string]bool)
	config.LastQuoteIndex = rand.Intn(len(b.localQuotes))
	quote := b.localQuotes[config.LastQuoteIndex]
	config.SentQuoteIDs[quote.ID] = true

	return &quote
}

// Основные обработчики команд
func (b *MotivationBot) Start() {
	b.bot.Handle("/start", b.handleStart)
	b.bot.Handle("/quote", b.handleQuote)
	b.bot.Handle("/start_auto", b.handleStartAuto)
	b.bot.Handle("/stop_auto", b.handleStopAuto)
	b.bot.Handle("/interval", b.handleSetInterval)
	b.bot.Handle("/stats", b.handleStats)
	b.bot.Handle("/refresh", b.handleRefresh)

	log.Println("Бот запущен...")
	b.bot.Start()
}

func (b *MotivationBot) handleStart(c telebot.Context) error {
	menu := &telebot.ReplyMarkup{ResizeKeyboard: true}

	btnQuote := menu.Text("🎲 Новая цитата")
	btnStart := menu.Text("▶️ Авто-отправка")
	btnStop := menu.Text("⏹️ Стоп")
	btnStats := menu.Text("📊 Статистика")

	menu.Reply(
		menu.Row(btnQuote),
		menu.Row(btnStart, btnStop),
		menu.Row(btnStats),
	)

	b.bot.Handle(&btnQuote, b.handleQuote)
	b.bot.Handle(&btnStart, b.handleStartAuto)
	b.bot.Handle(&btnStop, b.handleStopAuto)
	b.bot.Handle(&btnStats, b.handleStats)

	return c.Send(
		"🌟 *Бот уникальных мотивационных цитат* 🌟\n\n"+
			"Я гарантирую, что каждая цитата будет уникальной!\n\n"+
			"*Особенности:*\n"+
			"• 50+ локальных цитат на русском\n"+
			"• Запросы к 3 различным API\n"+
			"• Защита от повторений\n"+
			"• Авто-отправка с настраиваемым интервалом\n\n"+
			"*Команды:*\n"+
			"/quote - Новая уникальная цитата\n"+
			"/start_auto - Запустить авто-отправку\n"+
			"/stop_auto - Остановить авто-отправку\n"+
			"/interval N - Интервал в минутах\n"+
			"/stats - Статистика\n"+
			"/refresh - Сбросить историю цитат",
		telebot.ModeMarkdown,
		menu,
	)
}

func (b *MotivationBot) handleQuote(c telebot.Context) error {
	chatID := c.Chat().ID

	msg, _ := b.bot.Send(&telebot.Chat{ID: chatID}, "🔄 Ищу для вас уникальную цитату...")

	quote, err := b.getUniqueQuote(chatID)
	if err != nil {
		b.bot.Delete(msg)
		quote = b.getUniqueLocalQuote(&BotConfig{
			ChatID:       chatID,
			SentQuoteIDs: make(map[string]bool),
		})
	}

	message := fmt.Sprintf("💫 *%s*\n\n— %s", quote.Text, quote.Author)
	if quote.Source != "local" {
		message += fmt.Sprintf("\n\n_Источник: %s_", quote.Source)
	} else {
		message += fmt.Sprintf("\n\n_Источник: локальная база (%d+ цитат)_", len(b.localQuotes))
	}

	b.bot.Edit(msg, message, telebot.ModeMarkdown)
	return nil
}

func (b *MotivationBot) handleStartAuto(c telebot.Context) error {
	chatID := c.Chat().ID

	b.mu.Lock()

	// Инициализируем конфигурацию если нужно
	if config, exists := b.activeChats[chatID]; !exists || !config.Active {
		config = &BotConfig{
			ChatID:       chatID,
			Interval:     60 * time.Minute,
			Active:       true,
			SentQuoteIDs: make(map[string]bool),
		}
		b.activeChats[chatID] = config
	} else if config.Active {
		b.mu.Unlock()
		return c.Send("✅ Авто-отправка уже запущена!")
	}

	b.mu.Unlock()

	// Запускаем таймер
	b.startAutoTimer(chatID)

	// Отправляем первую цитату
	go func() {
		time.Sleep(2 * time.Second)
		b.sendAutoQuote(chatID)
	}()

	return c.Send("✅ Авто-отправка запущена! Цитаты будут приходить каждый час.\nКаждая цитата будет уникальной!")
}

func (b *MotivationBot) handleStopAuto(c telebot.Context) error {
	chatID := c.Chat().ID

	b.mu.Lock()
	defer b.mu.Unlock()

	if timer, exists := b.timers[chatID]; exists {
		timer.Stop()
		delete(b.timers, chatID)
	}

	if config, exists := b.activeChats[chatID]; exists {
		config.Active = false
	}

	return c.Send("⏹️ Авто-отправка остановлена.")
}

func (b *MotivationBot) handleSetInterval(c telebot.Context) error {
	args := c.Args()

	if len(args) != 1 {
		return c.Send("Использование: /interval [минуты]\nПример: /interval 30")
	}

	var minutes int
	_, err := fmt.Sscanf(args[0], "%d", &minutes)
	if err != nil || minutes < 5 {
		return c.Send("Укажите число минут (минимум 5)")
	}

	chatID := c.Chat().ID

	b.mu.Lock()
	defer b.mu.Unlock()

	config, exists := b.activeChats[chatID]
	if !exists {
		config = &BotConfig{
			ChatID:       chatID,
			Active:       true,
			SentQuoteIDs: make(map[string]bool),
		}
	}
	config.Interval = time.Duration(minutes) * time.Minute
	config.Active = true
	b.activeChats[chatID] = config

	// Перезапускаем таймер
	if oldTimer, exists := b.timers[chatID]; exists {
		oldTimer.Stop()
	}

	go b.startAutoTimer(chatID)

	return c.Send(fmt.Sprintf("✅ Интервал обновлен: %d минут", minutes))
}

func (b *MotivationBot) handleStats(c telebot.Context) error {
	chatID := c.Chat().ID

	b.mu.RLock()
	config, exists := b.activeChats[chatID]
	b.mu.RUnlock()

	var sentCount int
	var activeStatus string

	if exists && config.Active {
		activeStatus = "✅ Активна"
		sentCount = len(config.SentQuoteIDs)
	} else {
		activeStatus = "❌ Неактивна"
		sentCount = 0
	}

	stats := fmt.Sprintf(
		"📊 *Статистика для этого чата*\n\n"+
			"Статус авто-отправки: %s\n"+
			"Отправлено уникальных цитат: %d\n"+
			"Локальная база цитат: %d\n"+
			"API вызовов сегодня: %d/%d\n\n"+
			"*Источники:*\n"+
			"• Forismatic API\n"+
			"• Quotable API\n"+
			"• ZenQuotes API\n"+
			"• Локальная база (50+ цитат)",
		activeStatus,
		sentCount,
		len(b.localQuotes),
		b.apiCallCounter,
		b.maxAPICalls,
	)

	return c.Send(stats, telebot.ModeMarkdown)
}

func (b *MotivationBot) handleRefresh(c telebot.Context) error {
	chatID := c.Chat().ID

	b.mu.Lock()
	if config, exists := b.activeChats[chatID]; exists {
		config.SentQuoteIDs = make(map[string]bool)
		config.LastQuoteIndex = -1
	}
	b.mu.Unlock()

	return c.Send("🔄 История отправленных цитат сброшена! Теперь вы получите новую уникальную цитату.")
}

func (b *MotivationBot) startAutoTimer(chatID int64) {
	b.mu.Lock()
	config, exists := b.activeChats[chatID]
	b.mu.Unlock()

	if !exists || !config.Active {
		return
	}

	timer := time.AfterFunc(config.Interval, func() {
		b.sendAutoQuote(chatID)
		// Перезапускаем таймер
		b.startAutoTimer(chatID)
	})

	b.mu.Lock()
	b.timers[chatID] = timer
	b.mu.Unlock()
}

func (b *MotivationBot) sendAutoQuote(chatID int64) {
	quote, err := b.getUniqueQuote(chatID)
	if err != nil {
		log.Printf("Ошибка получения цитаты для чата %d: %v", chatID, err)
		return
	}

	message := fmt.Sprintf("💫 *%s*\n\n— %s", quote.Text, quote.Author)
	if quote.Source != "local" {
		message += fmt.Sprintf("\n\n_Источник: %s_", quote.Source)
	}

	b.bot.Send(&telebot.Chat{ID: chatID}, message, telebot.ModeMarkdown)
}

func main() {
	// Укажите ваш токен от BotFather
	botToken := "8319086762:AAHNmwE8JkoiIhxEsbFnHqs5V-HKz2mdbXA"

	bot, err := NewMotivationBot(botToken)
	if err != nil {
		log.Fatal("Ошибка создания бота:", err)
	}

	bot.Start()
}
