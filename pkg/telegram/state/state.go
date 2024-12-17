package state

import (
	"cmd/main.go/internal/storage"
	"cmd/main.go/pkg/excel"
	"fmt"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

type State interface {
	Handle(update tgbotapi.Update, user *UserContext) State
	ShowMenu(update tgbotapi.Update, user *UserContext) // Новый метод
}

type UserContext struct {
	state   State
	history []State
	Bot     *tgbotapi.BotAPI
	Storage storage.Storage
	Main    State
	Ex      excel.Excel
}

// SetState изменяет текущее состояние и сохраняет старое в историю
func (u *UserContext) SetState(state State) {
	// Сохраняем текущее состояние в историю перед сменой
	if u.state != nil {
		u.history = append(u.history, u.state)
	}
	u.state = state
}

// GetState возвращает текущее состояние
func (u *UserContext) GetState() State {
	return u.state
}

// RevertState возвращает предыдущее состояние из истории
func (u *UserContext) RevertState() {
	if len(u.history) > 0 {
		u.state = u.history[len(u.history)-1]
		u.history = u.history[:len(u.history)-1]
	} else {
		fmt.Println("Нет состояния для возврата")
	}
}
