package mainpricelist

import (
	"cmd/main.go/pkg/state"
	"fmt"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type EditPriceList struct {
	Step int
}

func (e *EditPriceList) ShowMenu(update tgbotapi.Update, user *state.UserContext) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите, как вы хотите изменить прайс-лист:\n1. В Telegram\n2. В Excel")
	user.Bot.Send(msg)
}

func (e *EditPriceList) Handle(update tgbotapi.Update, user *state.UserContext) State {
	switch e.Step {
	case 0:
		// Обрабатываем выбор пользователя
		if update.Message == nil {
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Пожалуйста, выберите действие.")
			user.Bot.Send(msg)
			return e
		}

		switch update.Message.Text {
		case "1":
			// Переход к редактированию прайс-листа в Telegram
			user.SetState(&EditPriceListInTelegram{})
			user.GetState().ShowMenu(update, user)
			return user.GetState()

		case "2":
			// Отправляем файл Excel пользователю
			filePath, err := excel.GetDatabase()
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Ошибка при создании файла: %v", err))
				user.Bot.Send(msg)
				return user.Main
			}

			file := tgbotapi.NewDocumentUpload(update.Message.Chat.ID, filePath)
			file.Caption = "Вот текущий прайс-лист. Внесите изменения и отправьте файл обратно."
			user.Bot.Send(file)

			// Устанавливаем следующий шаг
			e.Step = 1
			return e

		default:
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Некорректный выбор. Пожалуйста, выберите 1 или 2.")
			user.Bot.Send(msg)
			return e
		}

	case 1: // Ожидание файла
		if update.Message.Document == nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Пожалуйста, отправьте файл в формате .xlsx")
			user.Bot.Send(msg)
			return e
		}

		// Получаем ID файла и загружаем его
		fileID := update.Message.Document.FileID
		filePath, err := DownloadFile(user.Bot, fileID)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка загрузки файла: "+err.Error())
			user.Bot.Send(msg)
			return e
		}

		// Передаём файл в функцию для обработки
		err = excel.ParseIntoDatabase(filePath)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка обработки файла: "+err.Error())
			user.Bot.Send(msg)
			return e
		}

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "База данных успешно обновлена!")
		user.Bot.Send(msg)
		user.SetState(user.Main)
		user.GetState().ShowMenu(update, user)
		return user.Main
	}

	return e
}

// DownloadFile загружает файл, отправленный пользователем, и сохраняет его локально
func DownloadFile(bot *tgbotapi.BotAPI, fileID string) (string, error) {
	// Получаем объект файла через Bot API
	file, err := bot.GetFile(tgbotapi.FileConfig{FileID: fileID})
	if err != nil {
		return "", fmt.Errorf("ошибка получения файла: %w", err)
	}

	// Создаём путь к файлу
	localFilePath := filepath.Join("downloads", filepath.Base(file.FilePath))

	// Скачиваем файл через HTTP
	resp, err := http.Get(file.Link(bot.Token))
	if err != nil {
		return "", fmt.Errorf("ошибка скачивания файла: %w", err)
	}
	defer resp.Body.Close()

	// Создаём директорию для загрузок, если её нет
	if err := os.MkdirAll("downloads", os.ModePerm); err != nil {
		return "", fmt.Errorf("ошибка создания директории для загрузки: %w", err)
	}

	// Создаём локальный файл
	out, err := os.Create(localFilePath)
	if err != nil {
		return "", fmt.Errorf("ошибка создания локального файла: %w", err)
	}
	defer out.Close()

	// Копируем содержимое файла
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return "", fmt.Errorf("ошибка копирования содержимого файла: %w", err)
	}

	return localFilePath, nil
}
