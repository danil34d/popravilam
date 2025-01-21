package carmenu

import (
	"cmd/main.go/models"
	"cmd/main.go/pkg/telegram/state"
	"fmt"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"strconv"
)

type WaitingForCarNumber struct {
	Step         string // "waiting_for_car", "waiting_for_confirmation", "waiting_for_contractor"
	carNumber    string // Сохраняем номер машины для добавления
	contractorID int64  // Сохраняем ID контрагента, если нужно
}

func (s *WaitingForCarNumber) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	//нету меню
}

func (s *WaitingForCarNumber) Handle(update tgbotapi.Update, user *state.UserContext) state.State {
	if user == nil || user.Bot == nil || user.Storage == nil {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка: Система не инициализирована.")
		user.Bot.Send(msg)
		return nil
	}

	switch s.Step {
	case "":
		if update.Message == nil || update.Message.Text == "" {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите номер машины:")
			user.Bot.Send(msg)
			return nil
		}
		carNumber := update.Message.Text
		s.carNumber = carNumber

		priceLists, err := user.Storage.FindCar(carNumber)
		if err != nil {
			if err.Error() == "Car not found" {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Машина '%s' не найдена. Хотите добавить её? (Да/да/нет/Нет)", carNumber))
				user.Bot.Send(msg)
				s.Step = "waiting_for_confirmation"
			} else {
				fmt.Println("%v", err)
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при поиске машины.")
				user.Bot.Send(msg)
				user.SetState(user.Main)
				user.GetState().ShowMenu(update, user) // Отображаем главное меню с клавиатурой

			}
			return nil
		}

		// Формируем сообщение с прайслистами, выводим все поля
		message := models.PriecListToMessage(priceLists)
		// Отправляем сообщение пользователю
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, message)
		user.Bot.Send(msg)
		user.SetState(user.Main)
		user.GetState().ShowMenu(update, user) // Отображаем главное меню с клавиатурой
		return nil

	case "waiting_for_confirmation":
		if update.Message != nil {
			confirmation := update.Message.Text
			if confirmation == "Да" || confirmation == "да" {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите ID контрагента, к которому привязать машину")
				user.Bot.Send(msg)
				s.Step = "waiting_for_contractor"
			} else {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Операция отменена.")
				user.Bot.Send(msg)
				user.SetState(user.Main)
				user.GetState().ShowMenu(update, user) // Отображаем главное меню с клавиатурой

			}
			return nil
		}
	case "waiting_for_contractor":
		contractorID, err := strconv.Atoi(update.Message.Text)
		if err != nil || contractorID <= 0 {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверный ID контрагента. Попробуйте снова.")
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.GetState().ShowMenu(update, user) // Отображаем главное меню с клавиатурой
			return nil
		}

		err = user.Storage.AddCar(s.carNumber, strconv.Itoa(contractorID))
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при добавлении машины.")
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.GetState().ShowMenu(update, user)
		} else {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Машина '%s' успешно добавлена к контрагенту %d.", s.carNumber, contractorID))
			user.Bot.Send(msg)
			user.SetState(user.Main)
			user.GetState().ShowMenu(update, user) // Отображаем главное меню с клавиатурой
		}
		return nil
	}

	return s
}
