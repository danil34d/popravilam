package mainmenu

import (
	"cmd/main.go/pkg/carmenu"
	pricelist "cmd/main.go/pkg/pricelists"
	"cmd/main.go/pkg/state"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

// MainMenuState представляет состояние главного меню
type MainMenu struct {
}

// Handle обрабатывает обновления в главном меню
func (m *MainMenu) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	// Проверка, если обновление — это сообщение
	if update.Message != nil {
		// Логика обработки нажатия кнопок или команды пользователя
		switch update.Message.Command() {
		case "/find_car":
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите номер машины:")
			user.Bot.Send(msg)                                    // Просим ввести номер машины и на следующей итерации обрабатываем в следующем состоянии
			user.SetState(&carmenu.WaitingForCarNumber{Step: ""}) // Инициализация состояния
			return nil
		case "/show_main_price_list":
			// Переход в состояние для отображения прайслиста
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Пока не разработано")
			user.Bot.Send(msg)
			return nil
		case "/pricelists":
			// Переход в меню прайслистов
			user.SetState(&pricelist.PriceListMenu{})
			user.Main.ShowMenu(update, user) // Отображаем меню прайслистов
			return user.Main
		case "/contractors":
			// Переход в состояние для меню контрагентов
			return user.Main
		default:
			// Если команда не распознана, вернуть текущее состояние
			return m
		}
	}

	// Обработка нажатий на inline кнопки
	if update.CallbackQuery != nil {
		// Пример, если вам нужно обработать callback-запрос
		switch update.CallbackQuery.Data {
		case "/find_car":
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите номер машины:")
			user.Bot.Send(msg)
			user.SetState(&carmenu.WaitingForCarNumber{Step: ""})
			return nil
			// Добавьте другие кейсы для обработки callback-запросов, если нужно
		}

		// Возвращаем состояние, если нет обработанных команд
		return m
	}

	return m
}

// ShowMenu отображает главное меню с кнопками
func (m *MainMenu) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	// Формируем кнопки главного меню
	buttons := []tgbotapi.InlineKeyboardButton{
		tgbotapi.NewInlineKeyboardButtonData("Добавить машину", "/find_car"),
		tgbotapi.NewInlineKeyboardButtonData("Показать прайслист", "/show_main_price_list"),
		tgbotapi.NewInlineKeyboardButtonData("Меню прайслистов", "/pricelists"),
		tgbotapi.NewInlineKeyboardButtonData("Меню контрагентов", "/contractors"),
	}

	// Создаем клавиатуру
	keyboard := tgbotapi.NewInlineKeyboardMarkup(buttons)

	// Отправляем сообщение с кнопками в чат
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Главное меню:")
	msg.ReplyMarkup = keyboard
	user.Bot.Send(msg)
}
