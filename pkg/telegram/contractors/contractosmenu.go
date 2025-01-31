package contractors

import (
	"cmd/main.go/models"
	pricelist "cmd/main.go/pkg/telegram/pricelists"
	"cmd/main.go/pkg/telegram/state"
	"fmt"
	"github.com/go-telegram-bot-api/telegram-bot-api"
	"strconv"
	"strings"
)

type ContractorsMenu struct {
	contractors          []models.Contractor
	Step                 int
	SelectedContractorID int
}

func (s *ContractorsMenu) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	var chatID int64
	if update.Message != nil {
		chatID = update.Message.Chat.ID
	} else if update.CallbackQuery != nil {
		chatID = update.CallbackQuery.Message.Chat.ID
	} else {
		fmt.Println("Ошибка: ни Message, ни CallbackQuery в обновлении")
		return
	}

	// Создаем кнопки с callback_data
	addButton := tgbotapi.NewInlineKeyboardButtonData("Добавить контрагента", "add_contractor")
	editButton := tgbotapi.NewInlineKeyboardButtonData("Редактировать контрагента", "edit_contractor")
	mainMenuButton := tgbotapi.NewInlineKeyboardButtonData("Главное меню", "main_menu")

	// Создаем клавиатуру
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(addButton),
		tgbotapi.NewInlineKeyboardRow(editButton),
		tgbotapi.NewInlineKeyboardRow(mainMenuButton),
	)

	// Создаем сообщение с клавиатурой
	msg := tgbotapi.NewMessage(chatID, "Выберите действие:")
	msg.ReplyMarkup = keyboard

	// Отправляем сообщение
	user.Bot.Send(msg)
}

func (s *ContractorsMenu) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch s.Step {
	case 0:
		// Отображаем меню с кнопками
		s.ShowMenu(update, user)
		s.Step = 1
		return s

	case 1:
		if update.CallbackQuery == nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Пожалуйста, выберите действие с помощью кнопок.")
			user.Bot.Send(msg)
			return s
		}

		switch update.CallbackQuery.Data {
		case "add_contractor":
			user.SetState(&CreateContractor{Step: 1})
			user.GetState().ShowMenu(update, user)
			return user.GetState()

		case "edit_contractor":
			// Получаем список контрагентов

			tmp, err := user.Storage.GetAllContractors()
			s.contractors = tmp
			if err != nil {
				msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Ошибка при получении списка контрагентов: "+err.Error())
				user.Bot.Send(msg)
			}

			if len(s.contractors) == 0 {
				msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "📭 Список контрагентов пуст.")
				user.Bot.Send(msg)
			}
			var sb strings.Builder
			// Выводим список контрагентов с их ID
			sb.WriteString("📋 *Список контрагентов:*\n")
			for i, contractor := range s.contractors {
				sb.WriteString(fmt.Sprintf("%d. %s (ID: %d)\n", i+1, contractor.Name, contractor.ID))
			}
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, sb.String())
			msg.ParseMode = "Markdown"
			user.Bot.Send(msg)

			// Просим ввести номер
			msg = tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите номер контрагента, которого хотите отредактировать")
			user.Bot.Send(msg)
			s.Step = 2

		case "main_menu":
			user.SetState(user.Main)
			user.Main.ShowMenu(update, user)
			return user.Main

		default:
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Пожалуйста, выберите действие с помощью кнопок.")
			user.Bot.Send(msg)
			return s
		}

	case 2:
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Пожалуйста, введите номер контрагента.")
			user.Bot.Send(msg)
			return s
		}

		num, err := parseIDFromMessage(update.Message.Text)
		if err != nil && num < len(s.contractors)-1 && num > 1 {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный ввод. Убедитесь, что вы ввели целое число.")
			user.Bot.Send(msg)
			return s
		}

		id := s.contractors[num-1].ID

		contractor, err := user.Storage.FindContractorById(strconv.FormatInt(id, 10))
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Контрагент с ID %d не найден."))
			user.Bot.Send(msg)
			s.Step = 0
			s.ShowMenu(update, user)
			return s
		}

		s.SelectedContractorID = int(id)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf(
			"Контрагент найден: *%s*.\nВыберите действие:",
			contractor.Name,
		))
		msg.ParseMode = "Markdown"

		// Создаем кнопки для действий
		editNameButton := tgbotapi.NewInlineKeyboardButtonData("Редактировать имя", "edit_name")
		editMachinesButton := tgbotapi.NewInlineKeyboardButtonData("Редактировать список машин", "edit_machines")
		viewPriceListButton := tgbotapi.NewInlineKeyboardButtonData("Вывести прайслист", "view_pricelist")

		// Создаем клавиатуру
		keyboard := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(editNameButton),
			tgbotapi.NewInlineKeyboardRow(editMachinesButton),
			tgbotapi.NewInlineKeyboardRow(viewPriceListButton),
		)

		msg.ReplyMarkup = keyboard
		user.Bot.Send(msg)
		s.Step = 3
		return s

	case 3:
		if update.CallbackQuery == nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Пожалуйста, выберите действие с помощью кнопок.")
			user.Bot.Send(msg)
			return s
		}

		switch update.CallbackQuery.Data {
		case "edit_name":
			user.SetState(&EditContractorName{ContractorID: s.SelectedContractorID, Step: 0})
			user.GetState().ShowMenu(update, user)
			return user.GetState()

		case "edit_machines":
			user.SetState(&EditContractorMachines{ContractorID: s.SelectedContractorID, Step: 0})
			user.GetState().ShowMenu(update, user)
			return user.GetState()

		case "view_pricelist":
			priceLists, err := user.Storage.FindPriceListsByContractorID(s.SelectedContractorID)
			if err != nil {
				msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, fmt.Sprintf("Ошибка при получении прайс-листов: %v", err))
				user.Bot.Send(msg)
				user.SetState(user.Main)
				user.Main.ShowMenu(update, user)
				return user.Main
			}
			msgText := models.PriecListToMessage(priceLists)
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, msgText)
			msg.ParseMode = "Markdown"
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.Main.ShowMenu(update, user)
			return user.Main

		default:
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Пожалуйста, выберите действие с помощью кнопок.")
			user.Bot.Send(msg)
			return s
		}
	}

	return s
}

// parseIDFromMessage преобразует введённый текст в целое число (ID)
func parseIDFromMessage(text string) (int, error) {
	return strconv.Atoi(text)
}

// Состояние для создания контрагента
type CreateContractor struct {
	Step           int
	ContractorName string
}

func (s *CreateContractor) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите имя контрагента:")
	user.Bot.Send(msg)
	s.Step = 1
}

// Обработчик для создания контрагента
func (s *CreateContractor) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch s.Step {
	case 0:
		// Запрашиваем имя контрагента
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите имя контрагента:")
			user.Bot.Send(msg)
			s.Step = 1
			return nil
		} else {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "введено сообщение,а ожидается нажатие на кнопку")
			user.Bot.Send(msg)
			s.Step = 1
			return nil
		}

	case 1:
		// Получаем имя контрагента
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неверный запрос. Пожалуйста, отправьте сообщением имя клиента, не надо тыкать всё подряд.")
			user.Bot.Send(msg)
			return nil
		}

		s.ContractorName = update.Message.Text

		// Создаем контрагента
		contractor := models.Contractor{Name: s.ContractorName}
		err, contractorID := user.Storage.CreateContractor(contractor)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Ошибка при создании контрагента: %v", err))
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.GetState().ShowMenu(update, user)
			return nil
		}

		// Предлагаем добавить прайс-лист
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Контрагент *%s* успешно создан с id %d. Хотите добавить прайс-лист? Да/Нет/да/нет", s.ContractorName, contractorID))
		msg.ParseMode = "Markdown"
		user.Bot.Send(msg)
		s.Step = 2
		return nil

	case 2:
		// Обрабатываем выбор пользователя (добавить прайс-лист или нет)
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неверный запрос. Пожалуйста, выберите действие.")
			user.Bot.Send(msg)
			return nil
		}

		switch strings.ToLower(update.Message.Text) {
		case "да":
			// Перенаправляем пользователя к созданию прайс-листа
			user.SetState(&pricelist.CreatePriceList{ChatID: update.Message.Chat.ID})
			user.GetState().ShowMenu(update, user)
			return nil

		case "нет":
			// Возвращаемся в главное меню
			user.SetState(user.Main)
			user.Main.ShowMenu(update, user)
			return nil
		default:
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный выбор. Выберите действие:\nДа/Нет")
			user.Bot.Send(msg)
			return nil
		}
	}

	return nil
}

type EditContractorName struct {
	ContractorID int
	Step         int
}

func (e *EditContractorName) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Введите новое имя для контрагента:")
	user.Bot.Send(msg)
	e.Step++
}

func (e *EditContractorName) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch e.Step {
	case 0:
		// Запрос нового имени контрагента
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите новое имя для контрагента:")
		user.Bot.Send(msg)
		e.Step = 1
		return e

	case 1:
		// Сохраняем новое имя
		contractor := models.Contractor{ID: int64(e.ContractorID), Name: update.Message.Text}
		err := user.Storage.UpdateContractor(&contractor)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Ошибка при изменении имени контрагента: %v", err))
			user.Bot.Send(msg)
		} else {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Имя контрагента успешно изменено на %s.", update.Message.Text))
			user.Bot.Send(msg)
		}

		user.SetState(user.Main)
		user.Main.ShowMenu(update, user)
		return user.Main
	}

	return e
}

type EditContractorMachines struct {
	ContractorID int
	Step         int
}

func (e *EditContractorMachines) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	if update.CallbackQuery != nil {
		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Выберите действие:\n1. Добавить машину\n2. Удалить машину")
		user.Bot.Send(msg)
	}
	e.Step++
}

func (e *EditContractorMachines) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch e.Step {
	case 0:
		// Запрос списка действий
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите действие:\n1 чтобы Добавить машину\n2 чтобы Удалить машину")
		user.Bot.Send(msg)
		e.Step = 1
		return e

	case 1:
		// Обработка выбора действия
		switch update.Message.Text {
		case "1":
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите номер новой машины:")
			user.Bot.Send(msg)
			e.Step = 2
			return e
		case "2":
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите номер машины для удаления:")
			user.Bot.Send(msg)
			e.Step = 3
			return e
		default:
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный выбор. Попробуйте снова.")
			user.Bot.Send(msg)
			return e
		}

	case 2:
		// Добавление новой машины
		number := update.Message.Text
		err := user.Storage.AddCar(number, strconv.Itoa(e.ContractorID))
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при добавлении машины: "+err.Error())
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.GetState().ShowMenu(update, user)
			return e
		}
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Машина успешно добавлена.")
		user.Bot.Send(msg)
		user.SetState(user.Main)
		user.GetState().ShowMenu(update, user)
		return user.Main

	case 3:
		// Удаление машины
		number := update.Message.Text
		err := user.Storage.RemoveMachine(e.ContractorID, number)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при удалении машины: "+err.Error())
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.GetState().ShowMenu(update, user)
			return e
		}
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Машина успешно удалена.")
		user.Bot.Send(msg)
		user.SetState(user.Main)
		user.GetState().ShowMenu(update, user)
		return user.Main
	}
	return e
}

func parseInt(s string) (int, error) {
	val, err := strconv.Atoi(s)
	return val, err
}
