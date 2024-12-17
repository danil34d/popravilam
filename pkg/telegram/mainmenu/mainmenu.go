package mainmenu

import (
	"cmd/main.go/pkg/telegram/carmenu"
	"cmd/main.go/pkg/telegram/contractors"
	"cmd/main.go/pkg/telegram/mainpricelist"
	"cmd/main.go/pkg/telegram/pricelists"
	"cmd/main.go/pkg/telegram/state"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"log"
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
			user.Bot.Send(msg)
			user.SetState(&carmenu.WaitingForCarNumber{Step: ""}) // Инициализация состояния
			return nil
		case "/show_main_price_list":
			log.Println("Кнопка 'Показать прайслист' нажата")
			user.SetState(&mainpricelist.MainPriceList{})
			user.GetState().ShowMenu(update, user)
			return nil

		case "/pricelists":
			if user.Main == nil {
				log.Println("Ошибка: user.Main не инициализирован")
				return m
			}
			// Переход в меню прайслистов
			user.SetState(&pricelist.PriceListMenu{}) // Переход в состояние для прайслистов
			return user.Main                          // Не вызываем ShowMenu здесь
		case "/contractors":
			user.SetState(&contractors.ContractorsMenu{})
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите ID контрагента:")
			user.Bot.Send(msg)
			user.GetState().ShowMenu(update, user)
			return user.Main
		default:
			return m
		}
	}

	// Обработка нажатий на inline кнопки
	if update.CallbackQuery != nil {
		switch update.CallbackQuery.Data {
		case "/find_car":
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите номер машины:")
			user.Bot.Send(msg)
			user.SetState(&carmenu.WaitingForCarNumber{Step: ""})
			return nil
		case "/show_main_price_list":
			log.Println("Кнопка 'Показать прайслист' нажата")
			user.SetState(&mainpricelist.MainPriceList{})
			user.GetState().ShowMenu(update, user)
			return nil

		case "/pricelists":
			// Переход в меню прайслистов
			user.SetState(&pricelist.PriceListMenu{ChatID: update.CallbackQuery.Message.Chat.ID}) // Переход в состояние для прайслистов
			user.GetState().ShowMenu(update, user)
			return user.Main // Не вызываем ShowMenu здесь
		case "/contractors":
			user.SetState(&contractors.ContractorsMenu{Step: 1})
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите ID контрагента:")
			user.Bot.Send(msg)

			return user.Main
		default:
			return m
		}
	}

	return m
}

// ShowMenu отображает главное меню с кнопками
func (m *MainMenu) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	var chatID int64
	if update.Message != nil {
		chatID = update.Message.Chat.ID
	} else if update.CallbackQuery != nil {
		chatID = update.CallbackQuery.Message.Chat.ID
	} else {
		log.Println("Ошибка: ни Message, ни CallbackQuery в обновлении")
		return
	}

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
	msg := tgbotapi.NewMessage(chatID, "Главное меню:")
	msg.ReplyMarkup = keyboard
	user.Bot.Send(msg)
}
