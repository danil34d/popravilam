package main

import (
	"cmd/main.go/internal/storage"
	"cmd/main.go/pkg/mainmenu"
	"cmd/main.go/pkg/state"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

func main() {
	// Получаем токен бота
	botToken := "7864000041:AAGx_7WL1lSGOi-0WxRK_aKd39khkjA-XXE"

	// Инициализация бота
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Fatal(err)
	}

	// Устанавливаем режим логирования бота
	bot.Debug = true
	log.Printf("Authorized on account %s", bot.Self.UserName)

	// Настройка обновлений
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates, err := bot.GetUpdatesChan(u)
	if err != nil {
		log.Fatal(err)
	}

	// Инициализация хранилища
	mystorage, err := storage.NewStorage("./data/mydatabase.db")
	if err != nil {
		panic(err)
	}
	defer mystorage.Close()

	// Создаем контекст пользователя для обработки состояний
	userContext := &state.UserContext{
		Bot:     bot,
		Main:    &mainmenu.MainMenu{},
		Storage: mystorage,
	}

	// Устанавливаем начальное состояние для бота (главное меню)
	userContext.SetState(&mainmenu.MainMenu{})

	// Обрабатываем обновления
	for update := range updates {
		// Проверяем, если сообщение от пользователя
		if update.Message != nil || update.CallbackQuery != nil {
			// Если это первое сообщение пользователя, показываем главное меню
			if update.Message != nil && update.Message.Text == "/start" {
				// Показываем меню при первом взаимодействии
				userContext.GetState().ShowMenu(update, userContext)
			}

			// Обрабатываем текущее состояние
			currentState := userContext.GetState()
			currentState.Handle(update, userContext) // Просто вызываем обработку без возврата нового состояния
		}
	}
}
