package pricelist

import (
	"cmd/main.go/models"
	"cmd/main.go/pkg/state"

	"fmt"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"strconv"
)

type PriceListMenu struct {
	priceListID string
}

func (s *PriceListMenu) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	// Создаем клавиатуру с кнопками для выбора действия в меню прайслистов
	buttons := []tgbotapi.InlineKeyboardButton{
		tgbotapi.NewInlineKeyboardButtonData("Создать прайслист", "create_price_list"),
		tgbotapi.NewInlineKeyboardButtonData("Редактировать прайслист", "edit_price_list"),
		tgbotapi.NewInlineKeyboardButtonData("Показать прайслист", "show_price_list"),
	}

	// Создаем сообщение для пользователя
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите действие с прайслистом:")

	// Создаем клавиатуру с кнопками
	keyboard := tgbotapi.NewInlineKeyboardMarkup(buttons)

	// Передаем MessageConfig с клавиатурой
	msg.ReplyMarkup = keyboard

	// Отправляем сообщение с клавиатурой
	user.Bot.Send(msg)
}

func (s *PriceListMenu) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	// Проверяем, что update.CallbackQuery не nil
	if update.CallbackQuery != nil {
		switch update.CallbackQuery.Data {
		case "create_price_list":
			user.SetState(&CreatePriceList{Step: 1})
			return user.GetState()

		case "edit_price_list":
			user.SetState(&EditPriceList{Step: 1})
			return user.GetState()

		case "show_price_list":
			if update.Message == nil {
				msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Ошибка: сообщение не найдено.")
				user.Bot.Send(msg)
				return nil
			}
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите ID контрагента, чтобы получить список его прайс-листов:")
			user.Bot.Send(msg)
			user.SetState(&ShowPriceList{Step: 1})
			return user.GetState()

		default:
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неизвестная команда.")
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.Main.ShowMenu(update, user) // Отображаем главное меню
			return user.Main
		}
	}

	return nil
}

type CreatePriceList struct {
	Step      int
	PriceList models.PriceList
}

func (c *CreatePriceList) ShowMenu(update tgbotapi.Update, user *state.UserContext) {

}
func (c *CreatePriceList) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch c.Step {
	// Предыдущие шаги без изменений...
	case 7:
		contractorID, err := parseInt(update.Message.Text)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверный формат ID контрагента. Попробуйте снова.")
			user.Bot.Send(msg)
			return c
		}
		c.PriceList.ContractorID = int64(contractorID)

		err = user.Storage.CreatePriceList(&c.PriceList)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при сохранении прайслиста: "+err.Error())
			user.Bot.Send(msg)
		} else {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Прайс-лист успешно создан!")
			user.Bot.Send(msg)
		}

		user.SetState(user.Main)
		user.Main.ShowMenu(update, user) // Отображаем главное меню
		return user.Main
	}

	return c
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

func parseInt(s string) (int, error) {
	val, err := strconv.Atoi(s)
	return val, err
}

type EditPriceList struct {
	Step       int
	SelectedID int64
	TempData   models.PriceList
}

func (e *EditPriceList) ShowMenu(update tgbotapi.Update, user *state.UserContext) {

}
func (e *EditPriceList) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch e.Step {
	// Предыдущие шаги без изменений...
	case 6:
		if update.Message != nil {
			if update.Message.Text != "" {
				e.TempData.Description = update.Message.Text
			}
			err := user.Storage.UpdatePriceList(&e.TempData)
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при обновлении прайс-листа. Попробуйте позже.")
				user.Bot.Send(msg)
				user.SetState(user.Main)
				user.Main.ShowMenu(update, user) // Отображаем главное меню
				return user.Main
			}

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Прайс-лист успешно обновлен!")
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.Main.ShowMenu(update, user) // Отображаем главное меню
		}
	}

	return e
}

type ShowPriceList struct {
	Step                 int
	SelectedContractorID int
}

func (s *ShowPriceList) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
}
func (s *ShowPriceList) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch s.Step {
	case 0:
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите ID контрагента, чтобы получить список его прайс-листов:")
		user.Bot.Send(msg)
		s.Step = 1
		return s

	case 1:
		contractorID, err := parseIDFromMessage(update.Message.Text)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный ввод. Убедитесь, что вы ввели целое число.")
			user.Bot.Send(msg)
			return s
		}

		s.SelectedContractorID = contractorID

		priceLists, err := user.Storage.FindPriceListsByContractorID(contractorID)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Ошибка при получении прайс-листов: %v", err))
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.Main.ShowMenu(update, user) // Отображаем главное меню
			return user.Main
		}

		msgText := models.ToMessage(priceLists)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, msgText)
		msg.ParseMode = "Markdown"
		user.Bot.Send(msg)

		user.SetState(user.Main)
		user.Main.ShowMenu(update, user) // Отображаем главное меню
		return user.Main
	}

	return s
}

// parseIDFromMessage преобразует введённый текст в целое число (ID)
func parseIDFromMessage(text string) (int, error) {
	var id int
	_, err := fmt.Sscanf(text, "%d", &id)
	if err != nil {
		return 0, err
	}
	return id, nil
}
