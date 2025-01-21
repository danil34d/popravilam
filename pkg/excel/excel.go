package excel

import (
	"database/sql"
	"fmt"
	"github.com/xuri/excelize/v2"
	"os"
	"strconv"
	"time"
)

type Excel interface {
	GetDatabase() (string, error)
	ParseIntoDatabase(filePath string) error
}

type Excelimpl struct {
	db      *sql.DB
	filedir string // Директория для сохранения файлов
}

// Добавляем валидацию данных в Excel-файл
func addValidation(file *excelize.File, sheet, rangeStr, errorMsg string) {
	errorStyle := "stop"
	validation := &excelize.DataValidation{
		Type:             "custom",
		Formula1:         `LEN(TRIM(A1))>0`,
		Sqref:            rangeStr,
		Error:            &errorMsg,
		ErrorTitle:       stringPtr("Validation Error"),
		ErrorStyle:       &errorStyle,
		ShowErrorMessage: true,
	}
	file.AddDataValidation(sheet, validation)
}

// Вспомогательная функция для создания указателей на строки
func stringPtr(s string) *string {
	return &s
}

func (e *Excelimpl) UpdateRow(table string, id int, fields map[string]interface{}) error {
	tx, err := e.db.Begin()
	if err != nil {
		return fmt.Errorf("error starting transaction: %w", err)
	}

	// Получение старых данных
	query := fmt.Sprintf("SELECT * FROM %s WHERE id = ?", table)
	rows, err := tx.Query(query, id)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error fetching old data: %w", err)
	}
	defer rows.Close()

	// Получение имен столбцов
	columns, err := rows.Columns()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error getting column names: %w", err)
	}

	// Чтение старых данных
	oldData := make(map[string]interface{})
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range columns {
		valuePtrs[i] = &values[i]
	}

	if rows.Next() {
		if err := rows.Scan(valuePtrs...); err != nil {
			tx.Rollback()
			return fmt.Errorf("error scanning row: %w", err)
		}
		for i, col := range columns {
			oldData[col] = *(valuePtrs[i].(*interface{}))
		}
	}

	// Обновление данных
	updateQuery := "UPDATE " + table + " SET "
	args := []interface{}{}
	for field, value := range fields {
		updateQuery += fmt.Sprintf("%s = ?, ", field)
		args = append(args, value)
	}
	updateQuery = updateQuery[:len(updateQuery)-2] + " WHERE id = ?"
	args = append(args, id)

	if _, err := tx.Exec(updateQuery, args...); err != nil {
		tx.Rollback()
		return fmt.Errorf("error updating row: %w", err)
	}

	// Логирование изменений
	for field, newValue := range fields {
		if oldValue, exists := oldData[field]; exists && oldValue != newValue {
			_, err := tx.Exec(
				"INSERT INTO changes_log (table_name, record_id, field_name, old_value, new_value, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
				table, id, field, oldValue, newValue, time.Now(),
			)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("error logging change: %w", err)
			}
		}
	}

	return tx.Commit()
}

// NewExcelimpl создаёт новый экземпляр Excelimpl
func NewExcelimpl(db *sql.DB, filedir string) (*Excelimpl, error) {
	if db == nil {
		return nil, fmt.Errorf("database connection cannot be nil")
	}

	if _, err := os.Stat(filedir); os.IsNotExist(err) {
		if err := os.MkdirAll(filedir, os.ModePerm); err != nil {
			return nil, fmt.Errorf("failed to create directory %s: %w", filedir, err)
		}
	}

	return &Excelimpl{
		db:      db,
		filedir: filedir,
	}, nil
}
func (e *Excelimpl) GetDatabase() (string, error) {
	file := excelize.NewFile()

	// Экспортируем таблицу Подрядчики
	contractorsSheet := "Подрядчики"
	file.NewSheet(contractorsSheet)
	rows, err := e.db.Query("SELECT id, name FROM contractors")
	if err != nil {
		return "", fmt.Errorf("ошибка запроса данных из таблицы contractors: %w", err)
	}
	defer rows.Close()

	file.SetSheetRow(contractorsSheet, "A1", &[]string{"ID", "Название"})
	rowIndex := 2
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return "", fmt.Errorf("ошибка чтения данных из contractors: %w", err)
		}
		file.SetSheetRow(contractorsSheet, fmt.Sprintf("A%d", rowIndex), &[]interface{}{id, name})
		rowIndex++
	}

	// Экспортируем таблицу Машины
	machinesSheet := "Машины"
	file.NewSheet(machinesSheet)
	rows, err = e.db.Query("SELECT id, number, contractor_id FROM machines")
	if err != nil {
		return "", fmt.Errorf("ошибка запроса данных из таблицы machines: %w", err)
	}
	defer rows.Close()

	file.SetSheetRow(machinesSheet, "A1", &[]string{"ID", "Номер", "ID Подрядчика"})
	rowIndex = 2
	for rows.Next() {
		var id int
		var number string
		var contractorID int
		if err := rows.Scan(&id, &number, &contractorID); err != nil {
			return "", fmt.Errorf("ошибка чтения данных из machines: %w", err)
		}
		file.SetSheetRow(machinesSheet, fmt.Sprintf("A%d", rowIndex), &[]interface{}{id, number, contractorID})
		rowIndex++
	}

	// Экспортируем таблицу Прайс-листы
	priceListsSheet := "Прайс-листы"
	file.NewSheet(priceListsSheet)
	rows, err = e.db.Query(`
		SELECT id, name, driver_price, dispatcher_price, description, contractor_id 
		FROM price_lists`)
	if err != nil {
		return "", fmt.Errorf("ошибка запроса данных из таблицы price_lists: %w", err)
	}
	defer rows.Close()

	file.SetSheetRow(priceListsSheet, "A1", &[]string{"ID", "Название", "Цена Водителя", "Цена Диспетчера", "Цена за Куб Водителя", "Цена за Куб Диспетчера", "Описание", "ID Подрядчика"})
	rowIndex = 2
	for rows.Next() {
		var id int
		var name string
		var driverPrice, dispatcherPrice float64
		var description sql.NullString
		var contractorID sql.NullInt64
		if err := rows.Scan(&id, &name, &driverPrice, &dispatcherPrice, &description, &contractorID); err != nil {
			return "", fmt.Errorf("ошибка чтения данных из price_lists: %w", err)
		}
		driverPricePerCube := driverPrice / 30
		dispatcherPricePerCube := dispatcherPrice / 30
		file.SetSheetRow(priceListsSheet, fmt.Sprintf("A%d", rowIndex), &[]interface{}{
			id, name, driverPrice, dispatcherPrice, driverPricePerCube, dispatcherPricePerCube, description.String, contractorID.Int64,
		})
		rowIndex++
	}

	// Экспортируем таблицу Основной прайс-лист
	mainPriceListSheet := "Основной прайс-лист"
	file.NewSheet(mainPriceListSheet)
	rows, err = e.db.Query(`
		SELECT id, name, driver_price, dispatcher_price, description, is_washing_required 
		FROM main_price_list`)
	if err != nil {
		return "", fmt.Errorf("ошибка запроса данных из таблицы main_price_list: %w", err)
	}
	defer rows.Close()

	file.SetSheetRow(mainPriceListSheet, "A1", &[]string{"ID", "Название", "Цена Водителя", "Цена Диспетчера", "Цена за Куб Водителя", "Цена за Куб Диспетчера", "Описание", "Требуется Мойка"})
	rowIndex = 2
	for rows.Next() {
		var id int
		var name string
		var driverPrice, dispatcherPrice float64
		var description sql.NullString
		var isWashingRequired sql.NullString
		if err := rows.Scan(&id, &name, &driverPrice, &dispatcherPrice, &description, &isWashingRequired); err != nil {
			return "", fmt.Errorf("ошибка чтения данных из main_price_list: %w", err)
		}
		driverPricePerCube := driverPrice / 30
		dispatcherPricePerCube := dispatcherPrice / 30
		file.SetSheetRow(mainPriceListSheet, fmt.Sprintf("A%d", rowIndex), &[]interface{}{
			id, name, driverPrice, dispatcherPrice, driverPricePerCube, dispatcherPricePerCube, description.String, isWashingRequired.String,
		})
		rowIndex++
	}

	filePath := fmt.Sprintf("%s/database.xlsx", e.filedir)
	if err := file.SaveAs(filePath); err != nil {
		return "", fmt.Errorf("ошибка сохранения файла .xlsx: %w", err)
	}

	return filePath, nil
}
func (e *Excelimpl) ParseIntoDatabase(filePath string) error {
	// Открытие Excel файла
	file, err := excelize.OpenFile(filePath)
	if err != nil {
		return fmt.Errorf("ошибка открытия Excel файла: %w", err)
	}

	// Обработка листа "Подрядчики"
	contractorsSheet := "Подрядчики"
	rows, err := file.GetRows(contractorsSheet)
	if err != nil {
		return fmt.Errorf("ошибка чтения листа %s: %w", contractorsSheet, err)
	}

	// Пропускаем заголовок
	for _, row := range rows[1:] {
		if len(row) < 2 {
			continue
		}
		id := row[0]
		name := row[1]

		// Проверка на существование записи в БД
		_, err := e.db.Exec("INSERT OR REPLACE INTO contractors (id, name) VALUES (?, ?)", id, name)
		if err != nil {
			return fmt.Errorf("ошибка обновления записи подрядчика: %w", err)
		}
	}

	// Обработка листа "Машины"
	machinesSheet := "Машины"
	rows, err = file.GetRows(machinesSheet)
	if err != nil {
		return fmt.Errorf("ошибка чтения листа %s: %w", machinesSheet, err)
	}

	for _, row := range rows[1:] {
		if len(row) < 3 {
			continue
		}
		id := row[0]
		number := row[1]
		contractorID := row[2]

		// Обновление данных в БД
		_, err := e.db.Exec("INSERT OR REPLACE INTO machines (id, number, contractor_id) VALUES (?, ?, ?)", id, number, contractorID)
		if err != nil {
			return fmt.Errorf("ошибка обновления записи машины: %w", err)
		}
	}

	// Обработка листа "Прайс-листы"
	priceListsSheet := "Прайс-листы"
	rows, err = file.GetRows(priceListsSheet)
	if err != nil {
		return fmt.Errorf("ошибка чтения листа %s: %w", priceListsSheet, err)
	}

	for _, row := range rows[1:] {
		if len(row) < 8 {
			continue
		}
		id := row[0]
		name := row[1]
		driverPrice, err := strconv.ParseFloat(row[2], 64)
		if err != nil {
			return fmt.Errorf("ошибка преобразования цены водителя: %w", err)
		}
		dispatcherPrice, err := strconv.ParseFloat(row[3], 64)
		if err != nil {
			return fmt.Errorf("ошибка преобразования цены диспетчера: %w", err)
		}
		description := row[4]
		contractorID := row[5]
		driverPricePerCube := driverPrice / 30
		dispatcherPricePerCube := dispatcherPrice / 30

		// Обновление данных в БД
		_, err = e.db.Exec(`
			INSERT OR REPLACE INTO price_lists (id, name, driver_price, dispatcher_price, description, contractor_id) 
			VALUES (?, ?, ?, ?, ?, ?)`, id, name, driverPrice, dispatcherPrice, description, contractorID)
		if err != nil {
			return fmt.Errorf("ошибка обновления записи прайс-листа: %w", err)
		}

		// Обновление цен за куб водителя и диспетчера
		_, err = e.db.Exec(`
			UPDATE price_lists 
			SET driver_price_per_cube = ?, dispatcher_price_per_cube = ?
			WHERE id = ?`, driverPricePerCube, dispatcherPricePerCube, id)
		if err != nil {
			return fmt.Errorf("ошибка обновления цен за куб в прайс-листе: %w", err)
		}
	}

	// Обработка листа "Основной прайс-лист"
	mainPriceListSheet := "Основной прайс-лист"
	rows, err = file.GetRows(mainPriceListSheet)
	if err != nil {
		return fmt.Errorf("ошибка чтения листа %s: %w", mainPriceListSheet, err)
	}

	for _, row := range rows[1:] {
		if len(row) < 8 {
			continue
		}
		id := row[0]
		name := row[1]
		driverPrice, err := strconv.ParseFloat(row[2], 64)
		if err != nil {
			return fmt.Errorf("ошибка преобразования цены водителя: %w", err)
		}
		dispatcherPrice, err := strconv.ParseFloat(row[3], 64)
		if err != nil {
			return fmt.Errorf("ошибка преобразования цены диспетчера: %w", err)
		}
		description := row[4]
		isWashingRequired := row[5]
		driverPricePerCube := driverPrice / 30
		dispatcherPricePerCube := dispatcherPrice / 30

		// Обновление данных в БД
		_, err = e.db.Exec(`
			INSERT OR REPLACE INTO main_price_list (id, name, driver_price, dispatcher_price, description, is_washing_required) 
			VALUES (?, ?, ?, ?, ?, ?)`, id, name, driverPrice, dispatcherPrice, description, isWashingRequired)
		if err != nil {
			return fmt.Errorf("ошибка обновления записи основного прайс-листа: %w", err)
		}

		// Обновление цен за куб водителя и диспетчера
		_, err = e.db.Exec(`
			UPDATE main_price_list 
			SET driver_price_per_cube = ?, dispatcher_price_per_cube = ?
			WHERE id = ?`, driverPricePerCube, dispatcherPricePerCube, id)
		if err != nil {
			return fmt.Errorf("ошибка обновления цен за куб в основном прайс-листе: %w", err)
		}
	}

	// Обработка удалённых строк
	// Для каждой таблицы нужно удалить все строки, которые были удалены в Excel
	// Логика удаления будет зависеть от формата данных в Excel.

	return nil
}

func (e *Excelimpl) clearTable(tableName string) error {
	_, err := e.db.Exec(fmt.Sprintf("DELETE FROM %s", tableName))
	if err != nil {
		return fmt.Errorf("ошибка очистки таблицы %s: %w", tableName, err)
	}
	return nil
}
