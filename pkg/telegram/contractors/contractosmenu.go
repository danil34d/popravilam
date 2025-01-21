package contractors

import (
	"cmd/main.go/models"
	pricelist "cmd/main.go/pkg/telegram/pricelists"
	"cmd/main.go/pkg/telegram/state"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-telegram-bot-api/telegram-bot-api"
)

type ContractorsMenu struct {
	Step                 int
	SelectedContractorID int
}

func (s *ContractorsMenu) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
}
func (s *ContractorsMenu) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch s.Step {
	case 0:
		// Проверяем, что Message не nil
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неверный запрос. Пожалуйста, отправьте сообщение.")
			user.Bot.Send(msg)
			return s
		}

		// Запрашиваем у пользователя ID контрагента
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите ID контрагента:")
		user.Bot.Send(msg)
		s.Step = 1
		return s

	case 1:
		// Проверяем, что Message не nil
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неверный запрос. Пожалуйста, отправьте сообщение.")
			user.Bot.Send(msg)
			return s
		}

		// Получаем ID контрагента из сообщения пользователя
		id, err := parseIDFromMessage(update.Message.Text)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный ввод. Убедитесь, что вы ввели целое число.")
			user.Bot.Send(msg)
			return s
		}

		// Ищем контрагента в БД
		contractor, err := user.Storage.FindContractorById(strconv.Itoa(id))
		if err != nil {
			// Контрагент не найден, предлагаем создать нового
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf(
				"Контрагент с ID %d не найден. Хотите создать нового? (да/нет)", id))
			user.Bot.Send(msg)
			s.SelectedContractorID = id // Сохраняем ID для создания нового контрагента
			s.Step = 3                  // Переход к шагу подтверждения создания нового контрагента
			return s
		}

		// Сохраняем ID контрагента
		s.SelectedContractorID = id

		// Предлагаем пользователю действия
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf(
			"Контрагент найден: *%s*.\nВыберите действие:\n1. Редактировать имя\n2. Редактировать список машин\n3. Вывести прайслист",
			contractor.Name,
		))
		msg.ParseMode = "Markdown"
		user.Bot.Send(msg)
		s.Step = 2
		return s

	case 2:
		// Проверяем, что Message не nil
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неверный запрос. Пожалуйста, выберите действие.")
			user.Bot.Send(msg)
			return s
		}

		// Обрабатываем выбор пользователя
		switch update.Message.Text {
		case "1":
			user.SetState(&EditContractorName{ContractorID: s.SelectedContractorID,
				Step: 1})
			user.GetState().ShowMenu(update, user) // Переход к новому состоянию и отображение меню
			return user.GetState()

		case "2":
			user.SetState(&EditContractorMachines{ContractorID: s.SelectedContractorID,
				Step: 1})
			user.GetState().ShowMenu(update, user) // Переход к новому состоянию и отображение меню
			return user.GetState()

		case "3":
			priceLists, err := user.Storage.FindPriceListsByContractorID(s.SelectedContractorID)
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

		default:
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный выбор. Выберите действие:\n1. Редактировать имя\n2. Редактировать список машин\n3. Вывести прайслист")
			user.Bot.Send(msg)
			return s
		}

	case 3:
		// Подтверждение создания нового контрагента
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неверный запрос. Пожалуйста, введите 'да' или 'нет'.")
			user.Bot.Send(msg)
			return s
		}

		switch strings.ToLower(update.Message.Text) {
		case "да":
			// Создание нового контрагента
			user.SetState(&CreateContractor{})
			user.GetState().ShowMenu(update, user)
			return user.GetState()

		case "нет":
			// Возвращаемся в главное меню
			user.SetState(user.Main)
			user.Main.ShowMenu(update, user)
			return user.Main

		default:
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный ввод. Пожалуйста, введите 'да' или 'нет'.")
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
	// Запрашиваем имя контрагента
	if update.Message == nil {
		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неверный запрос. Пожалуйста, отправьте сообщение.")
		user.Bot.Send(msg)
		return
	}

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите имя контрагента:")
	user.Bot.Send(msg)
	s.Step = 1
}

// Обработчик для создания контрагента
func (s *CreateContractor) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch s.Step {
	case 0:
		// Запрашиваем имя контрагента
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неверный запрос. Пожалуйста, отправьте сообщение.")
			user.Bot.Send(msg)
			return nil
		}

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите имя контрагента:")
		user.Bot.Send(msg)
		s.Step = 1
		return nil

	case 1:
		// Получаем имя контрагента
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Неверный запрос. Пожалуйста, отправьте сообщение.")
			user.Bot.Send(msg)
			return nil
		}

		s.ContractorName = update.Message.Text

		// Создаем контрагента
		contractor := models.Contractor{Name: s.ContractorName}
		err := user.Storage.CreateContractor(contractor)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Ошибка при создании контрагента: %v", err))
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.GetState().ShowMenu(update, user)
			return nil
		}

		// Предлагаем добавить прайс-лист
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Контрагент *%s* успешно создан. Хотите добавить прайс-лист?\n\n1. Да\n2. Нет", s.ContractorName))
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

		switch update.Message.Text {
		case "1":
			// Перенаправляем пользователя к созданию прайс-листа
			user.SetState(&pricelist.CreatePriceList{})
			user.GetState().ShowMenu(update, user)
			return nil

		case "2":
			// Возвращаемся в главное меню
			user.SetState(user.Main)
			user.Main.ShowMenu(update, user)
			return nil

		default:
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный выбор. Выберите действие:\n1. Да\n2. Нет")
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
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите новое имя для контрагента:")
	user.Bot.Send(msg)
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
		// Сохранение нового имени
		newName := update.Message.Text
		err := user.Storage.UpdateContractorName(e.ContractorID, newName)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при обновлении имени: "+err.Error())
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.GetState().ShowMenu(update, user)
			return e
		}

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Имя контрагента успешно обновлено.")
		user.Bot.Send(msg)
		user.SetState(user.Main)
		user.GetState().ShowMenu(update, user)
		return user.Main
	}
	return e
}

type EditContractorMachines struct {
	ContractorID int
	Step         int
}

func (e *EditContractorMachines) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите действие:\n1. Добавить машину\n2. Удалить машину")
	user.Bot.Send(msg)
}

func (e *EditContractorMachines) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	switch e.Step {
	case 0:
		// Запрос списка действий
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите действие:\n1. Добавить машину\n2. Удалить машину")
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
