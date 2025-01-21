package models

import (
	"fmt"
	"strings"
)

type PriceList struct {
	ID                     int64   `json:"id"`               // Уникальный идентификатор
	Name                   string  `json:"name"`             // Наименование товара
	DriverPrice            float64 `json:"driver_price"`     // Цена для водителя
	DispatcherPrice        float64 `json:"dispatcher_price"` // Цена для диспетчера
	DriverPricePerCube     int
	DispatcherPricePerCube int
	Description            string `json:"description"`   // Описание работы с товаром
	ContractorID           int64  `json:"contractor_id"` // ID контрагента, если привязан
}

type Contractor struct {
	ID   int64  `json:"id"`   // Уникальный идентификатор
	Name string `json:"name"` // Название контрагента
}

type Machine struct {
	ID           int64  `json:"id"`            // Уникальный идентификатор
	Number       string `json:"number"`        // Нормализованный номер машины
	ContractorID int64  `json:"contractor_id"` // ID контрагента, к которому привязана машина
}

func PriecListToMessage(priceLists []PriceList) string {
	if len(priceLists) == 0 {
		return "📭 Список прайс-листов этого контрагента пуст."
	}

	var sb strings.Builder
	sb.WriteString("📋 *Список прайс-листов:*\n")
	for _, item := range priceLists {
		driverCube := item.DriverPrice / 30
		dispatcherCube := item.DispatcherPrice / 30
		sb.WriteString(fmt.Sprintf(
			"🆔 *ID*: %d\n📦 *Наименование*: %s\n👷‍♂️ *Цена для водителя*: %.0fРублей\n🧑‍💼 *Цена для диспетчера*: %.0fРублей\n📐 *Цена за куб для водителя*: %.0fРублей\n📐 *Цена за куб для диспетчера*: %.0fРублей\n📜 *Описание*: %s\n🏢 *Контрагент ID*: %d\n\n",
			item.ID, item.Name, item.DriverPrice, item.DispatcherPrice, driverCube, dispatcherCube, item.Description, item.ContractorID,
		))
	}

	return sb.String()
}

type MainPriceList struct {
	ID                int64    `json:"id"`
	Name              string   `json:"name"`
	DriverPrice       float64  `json:"driver_price"`
	DispatcherPrice   float64  `json:"dispatcher_price"`
	Description       *string  `json:"description"` // Используем указатель для nullable поля
	IsWashingRequired *string  `json:"is_washing_required"`
	MachineNumbers    []string `json:"machine_numbers"`
	ContractorName    *string  `json:"contractor_name"`
}

// MainPriceListToMessage формирует сообщение на основе списка MainPriceList
func MainPriceListToMessage(mainPriceLists []MainPriceList) string {
	if len(mainPriceLists) == 0 {
		return "📭 Список главных прайс-листов пуст."
	}

	var sb strings.Builder
	sb.WriteString("📋 *Список главных прайс-листов:\n")
	for _, item := range mainPriceLists {
		driverCube := item.DriverPrice / 30
		dispatcherCube := item.DispatcherPrice / 30

		machineNumbers := "🚫 Нет машин"
		if len(item.MachineNumbers) > 0 {
			machineNumbers = strings.Join(item.MachineNumbers, ", ")
		}

		washingRequired := "❓ Не указано"
		if item.IsWashingRequired != nil && *item.IsWashingRequired != "" {
			washingRequired = *item.IsWashingRequired
		}

		description := "📄 Нет описания"
		if item.Description != nil {
			description = *item.Description
		}

		// Убираем контрагента из вывода
		sb.WriteString(fmt.Sprintf(
			"🆔 *ID*: %d\n📦 *Наименование*: %s\n👷‍♂️ *Цена для водителя*: %.0fРублей\n🧑‍💼 *Цена для диспетчера*: %.0fРублей\n📐 *Цена за куб для водителя*: %.0fРублей\n📐 *Цена за куб для диспетчера*: %.0fРублей\n📄 *Описание*: %s\n🧼 *Требуется мойка*: %s\n🚚 *Машины*: %s\n\n",
			item.ID, item.Name, item.DriverPrice, item.DispatcherPrice, driverCube, dispatcherCube, description, washingRequired, machineNumbers,
		))
	}

	return sb.String()
}
