package models

import (
	"fmt"
	"strings"
)

type PriceList struct {
	ID              int64   `json:"id"`               // Уникальный идентификатор
	Name            string  `json:"name"`             // Наименование товара
	DriverPrice     float64 `json:"driver_price"`     // Цена для водителя
	DispatcherPrice float64 `json:"dispatcher_price"` // Цена для диспетчера
	PricePerCube    float64 `json:"price_per_cube"`   // Цена за куб (рассчитывается автоматически)
	Description     string  `json:"description"`      // Описание работы с товаром
	ContractorID    int64   `json:"contractor_id"`    // ID контрагента, если привязан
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

func ToMessage(priceLists []PriceList) string {
	if len(priceLists) == 0 {
		return "Список прайс-листов этого контрагента пуст."
	}

	var sb strings.Builder
	sb.WriteString("📋 *Список прайс-листов:*\n\n")
	for _, item := range priceLists {
		sb.WriteString(fmt.Sprintf(
			"🆔 *ID*: %d\n📦 *Наименование*: %s\n💰 *Цена для водителя*: %.2f\n📈 *Цена для диспетчера*: %.2f\n📐 *Цена за куб*: %.2f\n📜 *Описание*: %s\n🛠️ *Контрагент ID*: %d\n\n",
			item.ID, item.Name, item.DriverPrice, item.DispatcherPrice, item.PricePerCube, item.Description, item.ContractorID,
		))
	}

	return sb.String()
}
