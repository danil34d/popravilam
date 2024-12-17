package pricelist

import (
	"cmd/main.go/models"
	"cmd/main.go/pkg/telegram/state"
	"strings"

	"fmt"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"strconv"
)

type PriceListMenu struct {
	priceListID string
	ChatID      int64
}

func (s *PriceListMenu) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	// Создаем клавиатуру с кнопками для выбора действия в меню прайслистов
	buttons := []tgbotapi.InlineKeyboardButton{
		tgbotapi.NewInlineKeyboardButtonData("Создать прайслист", "create_price_list"),
		tgbotapi.NewInlineKeyboardButtonData("Редактировать прайслист", "edit_price_list"),
		tgbotapi.NewInlineKeyboardButtonData("Показать прайслист", "show_price_list"),
	}

	// Создаем сообщение для пользователя
	msg := tgbotapi.NewMessage(s.ChatID, "Выберите действие с прайслистом:")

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
		// Используем update.CallbackQuery.Message для получения сообщения
		switch update.CallbackQuery.Data {
		case "create_price_list":
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите название прайслиста")
			user.Bot.Send(msg)
			user.SetState(&CreatePriceList{Step: 2})

			return user.GetState()

		case "edit_price_list":
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите ID прайслиста")
			user.Bot.Send(msg)
			user.SetState(&EditPriceList{Step: 1})
			return user.GetState()

		case "show_price_list":
			// Используем update.CallbackQuery.Message вместо update.Message
			if update.CallbackQuery.Message == nil {
				msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Ошибка: сообщение не найдено.")
				user.Bot.Send(msg)
				return nil
			}
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите ID контрагента, чтобы получить список его прайслистов:")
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
	ChatID    int64
}

func (c *CreatePriceList) ShowMenu(update tgbotapi.Update, user *state.UserContext) {

}

func (c *CreatePriceList) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch c.Step {
	case 1:
		msg := tgbotapi.NewMessage(c.ChatID, "Введите название прайслиста.")
		user.Bot.Send(msg)
		c.Step++
		return c

	case 2:
		c.PriceList.Name = update.Message.Text
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите цену водителя.")
		user.Bot.Send(msg)
		c.Step++
		return c

	case 3:
		driverPrice, err := parseFloat(update.Message.Text)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверный формат цены. Попробуйте снова.")
			user.Bot.Send(msg)
			return c
		}
		c.PriceList.DriverPrice = driverPrice
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите цену диспетчера.")
		user.Bot.Send(msg)
		c.Step++
		return c

	case 4:
		dispatcherPrice, err := parseFloat(update.Message.Text)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверный формат цены. Попробуйте снова.")
			user.Bot.Send(msg)
			return c
		}
		c.PriceList.DispatcherPrice = dispatcherPrice
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите цену за куб.")
		user.Bot.Send(msg)
		c.Step++
		return c

	case 5:
		pricePerCube, err := parseFloat(update.Message.Text)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверный формат цены. Попробуйте снова.")
			user.Bot.Send(msg)
			return c
		}
		c.PriceList.PricePerCube = pricePerCube
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите описание прайслиста.")
		user.Bot.Send(msg)
		c.Step++
		return c

	case 6:
		c.PriceList.Description = update.Message.Text
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите ID контрагента.")
		user.Bot.Send(msg)
		c.Step++
		return c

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
		user.GetState().ShowMenu(update, user)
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
	case 1:
		// Шаг 1: Запросить у пользователя ID прайс-листа для редактирования
		if update.Message != nil {
			var id int64
			_, err := fmt.Sscanf(update.Message.Text, "%d", &id)
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный ID. Попробуйте снова.")
				user.Bot.Send(msg)
				return e
			}

			priceList, err := user.Storage.FindPriceListByID(int(id))
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при получении прайс-листа. Попробуйте позже.")
				user.Bot.Send(msg)
				user.SetState(user.Main)
				return nil
			}

			if err != nil && strings.Contains(err.Error(), "not found") {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Прайс-лист с указанным ID не найден. Попробуйте снова.")
				user.Bot.Send(msg)
				return e
			}

			e.SelectedID = id
			e.TempData = priceList
			e.Step = 2
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите новое имя прайслиста (или оставьте текущее: \""+priceList.Name+"\").")
			user.Bot.Send(msg)
		}

	case 2:
		// Шаг 2: Запросить новое имя прайслиста
		if update.Message != nil {
			if update.Message.Text != "" {
				e.TempData.Name = update.Message.Text
			}
			e.Step = 3
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите новую цену для водителя (текущее значение: "+fmt.Sprintf("%.2f", e.TempData.DriverPrice)+").")
			user.Bot.Send(msg)
		}

	case 3:
		// Шаг 3: Запросить новую цену для водителя
		if update.Message != nil {
			var driverPrice float64
			_, err := fmt.Sscanf(update.Message.Text, "%f", &driverPrice)
			if err == nil {
				e.TempData.DriverPrice = driverPrice
			}
			e.Step = 4
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите новую цену для диспетчера (текущее значение: "+fmt.Sprintf("%.2f", e.TempData.DispatcherPrice)+").")
			user.Bot.Send(msg)
		}

	case 4:
		// Шаг 4: Запросить новую цену для диспетчера
		if update.Message != nil {
			var dispatcherPrice float64
			_, err := fmt.Sscanf(update.Message.Text, "%f", &dispatcherPrice)
			if err == nil {
				e.TempData.DispatcherPrice = dispatcherPrice
			}
			e.Step = 5
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите новую цену за куб (текущее значение: "+fmt.Sprintf("%.2f", e.TempData.PricePerCube)+").")
			user.Bot.Send(msg)
		}

	case 5:
		// Шаг 5: Запросить новую цену за куб
		if update.Message != nil {
			var pricePerCube float64
			_, err := fmt.Sscanf(update.Message.Text, "%f", &pricePerCube)
			if err == nil {
				e.TempData.PricePerCube = pricePerCube
			}
			e.Step = 6
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите новое описание (текущее значение: \""+e.TempData.Description+"\").")
			user.Bot.Send(msg)
		}

	case 6:
		// Шаг 6: Запросить новое описание
		if update.Message != nil {
			if update.Message.Text != "" {
				e.TempData.Description = update.Message.Text
			}
			err := user.Storage.UpdatePriceList(&e.TempData)
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при обновлении прайс-листа. Попробуйте позже.")
				user.Bot.Send(msg)
				user.SetState(user.Main)
				return nil
			}

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Прайс-лист успешно обновлен!")
			user.Bot.Send(msg)
			user.SetState(user.Main)

			user.GetState().ShowMenu(update, user)
		}
	}

	return e
}

type ShowPriceList struct {
	Step                 int
	SelectedContractorID int
	ChatID               int64
}

func (s *ShowPriceList) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
}
func (s *ShowPriceList) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch s.Step {
	case 0:
		if s.ChatID > 0 {
			msg := tgbotapi.NewMessage(s.ChatID, "Введите ID контрагента, чтобы получить список его прайс-листов:")
			user.Bot.Send(msg)
		} else {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите ID контрагента, чтобы получить список его прайс-листов:")
			user.Bot.Send(msg)
			s.Step = 1
			return s
		}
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

		msgText := models.PriecListToMessage(priceLists)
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
