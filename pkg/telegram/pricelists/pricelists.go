package pricelist

import (
	"cmd/main.go/models"
	"cmd/main.go/pkg/telegram/state"
	"log"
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
	var chatID int64
	if update.Message != nil {
		chatID = update.Message.Chat.ID
	} else if update.CallbackQuery != nil {
		chatID = update.CallbackQuery.Message.Chat.ID
	} else {
		log.Println("Ошибка: ни Message, ни CallbackQuery в обновлении")
		return
	}

	// Формируем текстовое сообщение с описанием меню
	menuText := `Меню прайслистов:
1️⃣ Создать прайслист
2️⃣ Редактировать прайслист
3️⃣ Показать прайслист
4️⃣ Вернуться в главное меню`

	// Отправляем текстовое сообщение с описанием
	textMsg := tgbotapi.NewMessage(chatID, menuText)
	user.Bot.Send(textMsg)

	// Формируем кнопки с номерами
	buttons := [][]tgbotapi.InlineKeyboardButton{
		{tgbotapi.NewInlineKeyboardButtonData("1️⃣", "create_price_list")},
		{tgbotapi.NewInlineKeyboardButtonData("2️⃣", "edit_price_list")},
		{tgbotapi.NewInlineKeyboardButtonData("3️⃣", "show_price_list")},
		{tgbotapi.NewInlineKeyboardButtonData("4️⃣ Вернуться в главное меню", "main_menu")},
	}

	// Создаем клавиатуру
	keyboard := tgbotapi.NewInlineKeyboardMarkup(buttons...)

	// Отправляем сообщение с кнопками
	buttonMsg := tgbotapi.NewMessage(chatID, "Выберите действие:")
	buttonMsg.ReplyMarkup = keyboard
	user.Bot.Send(buttonMsg)
}

func (s *PriceListMenu) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	// Проверяем, что update.CallbackQuery не nil
	if update.CallbackQuery != nil {
		// Используем update.CallbackQuery.Message для получения сообщения
		switch update.CallbackQuery.Data {
		case "create_price_list":

			user.SetState(&CreatePriceList{ChatID: update.CallbackQuery.Message.Chat.ID})
			user.GetState().ShowMenu(update, user)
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

		case "main_menu":
			user.SetState(user.Main)
			user.Main.ShowMenu(update, user) // Отображаем главное меню
			return user.Main
		default:
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неизвестная команда.")
			user.Bot.Send(msg)
			user.GetState().ShowMenu(update, user)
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
	// Получаем список прайс-листов
	priceLists, err := user.Storage.GetAllMainPriceLists()
	if err != nil {
		msg := tgbotapi.NewMessage(c.ChatID, "Ошибка при получении списка прайс-листов: "+err.Error())
		user.Bot.Send(msg)
		return
	}

	if len(priceLists) == 0 {
		msg := tgbotapi.NewMessage(c.ChatID, "📭 Список главных прайс-листов пуст.")
		user.Bot.Send(msg)
		return
	}

	// Создаём сообщение с пронумерованным списком
	var sb strings.Builder
	sb.WriteString("📋 *Список прайс-листов:*\n")
	for i, item := range priceLists {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, item.Name))
	}

	msg := tgbotapi.NewMessage(c.ChatID, sb.String())
	msg.ParseMode = "Markdown"
	user.Bot.Send(msg)

	// Просим ввести номер
	msg = tgbotapi.NewMessage(c.ChatID, "Введите номер наименования прайслиста, который хотите выбрать.")
	user.Bot.Send(msg)
	c.Step = 2
}

func (c *CreatePriceList) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch c.Step {
	case 1:
		// Начальное состояние
		msg := tgbotapi.NewMessage(c.ChatID, "Введите название прайслиста.")
		user.Bot.Send(msg)
		c.Step++
		return c

	case 2:
		// Обработка выбора прайс-листа по номеру
		number, err := parseInt(update.Message.Text)
		if err != nil || number <= 0 {
			msg := tgbotapi.NewMessage(c.ChatID, "Неверный номер. Попробуйте снова.")
			user.Bot.Send(msg)
			return c
		}

		priceLists, err := user.Storage.GetAllMainPriceLists()
		if err != nil {
			msg := tgbotapi.NewMessage(c.ChatID, "Ошибка при получении списка прайс-листов: "+err.Error())
			user.Bot.Send(msg)
			return c
		}

		if number > len(priceLists) {
			msg := tgbotapi.NewMessage(c.ChatID, "Неверный номер. Попробуйте снова.")
			user.Bot.Send(msg)
			return c
		}

		// Сохраняем выбранное имя
		c.PriceList.Name = priceLists[number-1].Name

		// Переходим к следующему шагу
		msg := tgbotapi.NewMessage(c.ChatID, "Введите цену водителя.")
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
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите описание прайслиста.")
		user.Bot.Send(msg)
		c.Step++
		return c

	case 5:
		c.PriceList.Description = update.Message.Text

		// Получаем список контрагентов
		contractors, err := user.Storage.GetAllContractors()
		if err != nil {
			msg := tgbotapi.NewMessage(c.ChatID, "Ошибка при получении списка контрагентов: "+err.Error())
			user.Bot.Send(msg)
			return c
		}

		if len(contractors) == 0 {
			msg := tgbotapi.NewMessage(c.ChatID, "📭 Список контрагентов пуст.")
			user.Bot.Send(msg)
			return c
		}

		// Выводим список контрагентов с их ID
		var sb strings.Builder
		sb.WriteString("📋 *Список контрагентов:*\n")
		for i, contractor := range contractors {
			sb.WriteString(fmt.Sprintf("%d. %s (ID: %d)\n", i+1, contractor.Name, contractor.ID))
		}

		msg := tgbotapi.NewMessage(c.ChatID, sb.String())
		msg.ParseMode = "Markdown"
		user.Bot.Send(msg)

		// Просим ввести номер
		msg = tgbotapi.NewMessage(c.ChatID, "Введите номер контрагента, которому будет принадлежать прайс-лист.")
		user.Bot.Send(msg)
		c.Step++
		return c

	case 6:
		// Обработка выбора контрагента по номеру
		number, err := parseInt(update.Message.Text)
		if err != nil || number <= 0 {
			msg := tgbotapi.NewMessage(c.ChatID, "Неверный номер. Попробуйте снова.")
			user.Bot.Send(msg)
			return c
		}

		contractors, err := user.Storage.GetAllContractors()
		if err != nil {
			msg := tgbotapi.NewMessage(c.ChatID, "Ошибка при получении списка контрагентов: "+err.Error())
			user.Bot.Send(msg)
			return c
		}

		if number > len(contractors) {
			msg := tgbotapi.NewMessage(c.ChatID, "Неверный номер. Попробуйте снова.")
			user.Bot.Send(msg)
			return c
		}

		// Сохраняем выбранный ID контрагента
		c.PriceList.ContractorID = contractors[number-1].ID

		// Сохраняем прайс-лист
		err = user.Storage.CreatePriceList(&c.PriceList)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при сохранении прайслиста: "+err.Error())
			user.Bot.Send(msg)
		} else {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Прайс-лист успешно создан!")
			user.Bot.Send(msg)
		}

		// Возврат в главное меню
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
				fmt.Println("\t\t\n\n", err, "\n")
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

		// Шаг 6: Запросить новое описание
		if update.Message != nil {
			if update.Message.Text != "" {
				e.TempData.Description = update.Message.Text
			}
			err := user.Storage.UpdatePriceList(&e.TempData)
			if err != nil {
				fmt.Println("\t\t\n\n", err, "\n")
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
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный ввод. Убедитесь, что вы ввели целое число.")
			user.Bot.Send(msg)
			return nil
		}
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
