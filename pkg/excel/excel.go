package excel

import (
	"database/sql"
	"fmt"
	"github.com/xuri/excelize/v2"
	"os"
	"path/filepath"
	"strconv"
)

type Excel interface {
	// Экспорт данных из БД в Excel-файл
	GetDatabase() (string, error)
	// Импорт данных из Excel-файла в БД
	ParseIntoDatabase(filePath string) error
}

type Excelimpl struct {
	db      *sql.DB
	filedir string // Директория для сохранения файлов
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

// GetDatabase экспортирует данные из БД в Excel-файл
func (e *Excelimpl) GetDatabase() (string, error) {
	file := excelize.NewFile()

	// Таблицы для экспорта
	tables := []struct {
		name    string
		sheet   string
		headers []string
		query   string
	}{
		{
			name:    "Подрядчики",
			sheet:   "Подрядчики",
			headers: []string{"ID", "Название"},
			query:   "SELECT id, name FROM contractors",
		},
		{
			name:    "Машины",
			sheet:   "Машины",
			headers: []string{"ID", "Номер", "ID Подрядчика"},
			query:   "SELECT id, number, contractor_id FROM machines",
		},
		{
			name:    "Прайс-листы",
			sheet:   "Прайс-листы",
			headers: []string{"ID", "Название", "Цена Водителя", "Цена Диспетчера", "Цена за куб Водителя", "Цена за куб Диспетчера", "Описание", "ID Подрядчика"},
			query:   "SELECT id, name, driver_price, dispatcher_price, driver_price_per_cube, dispatcher_price_per_cube, description, contractor_id FROM price_lists",
		},
		{
			name:    "Основные Прайс-листы",
			sheet:   "Основные Прайс-листы",
			headers: []string{"ID", "Название", "Цена Водителя", "Цена Диспетчера", "Цена за куб Водителя", "Цена за куб Диспетчера", "Описание", "Нужна мойка"},
			query:   "SELECT id, name, driver_price, dispatcher_price, driver_price_per_cube, dispatcher_price_per_cube, description, is_washing_required FROM main_price_list",
		},
		{
			name:    "Лог Изменений",
			sheet:   "Лог Изменений",
			headers: []string{"ID", "Таблица", "ID Записи", "Поле", "Старое значение", "Новое значение", "Дата обновления"},
			query:   "SELECT id, table_name, record_id, field_name, old_value, new_value, updated_at FROM changes_log",
		},
	}

	for _, table := range tables {
		file.NewSheet(table.sheet)
		file.SetSheetRow(table.sheet, "A1", &table.headers)

		rows, err := e.db.Query(table.query)
		if err != nil {
			return "", fmt.Errorf("ошибка запроса данных из таблицы %s: %w", table.name, err)
		}
		defer rows.Close()

		rowIndex := 2
		for rows.Next() {
			columns := make([]interface{}, len(table.headers))
			columnPointers := make([]interface{}, len(table.headers))
			for i := range columns {
				columnPointers[i] = &columns[i]
			}

			if err := rows.Scan(columnPointers...); err != nil {
				return "", fmt.Errorf("ошибка чтения данных из таблицы %s: %w", table.name, err)
			}

			file.SetSheetRow(table.sheet, fmt.Sprintf("A%d", rowIndex), &columns)
			rowIndex++
		}
	}

	// Устанавливаем путь для сохранения файла
	filePath := filepath.Join(e.filedir, "database.xlsx")
	if err := file.SaveAs(filePath); err != nil {
		return "", fmt.Errorf("ошибка сохранения файла .xlsx: %w", err)
	}

	return filePath, nil
}

// ParseIntoDatabase импортирует данные из Excel-файла в БД
func (e *Excelimpl) ParseIntoDatabase(filePath string) error {
	// Открытие файла Excel
	file, err := excelize.OpenFile(filePath)
	if err != nil {
		return fmt.Errorf("ошибка открытия файла Excel: %w", err)
	}

	// Массив с данными для импортирования
	tables := []struct {
		sheet       string
		headers     []string
		selectQuery string
		insert      string
		update      string
	}{
		{
			sheet:       "Основные Прайс-листы",
			headers:     []string{"ID", "Название", "Цена Водителя", "Цена Диспетчера", "Цена за куб Водителя", "Цена за куб Диспетчера", "Описание", "Нужна мойка"},
			selectQuery: "SELECT COUNT(*) FROM main_price_list WHERE id = ?",
			insert:      "INSERT INTO main_price_list (id, name, driver_price, dispatcher_price, driver_price_per_cube, dispatcher_price_per_cube, description, is_washing_required) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			update:      "UPDATE main_price_list SET name = ?, driver_price = ?, dispatcher_price = ?, driver_price_per_cube = ?, dispatcher_price_per_cube = ?, description = ?, is_washing_required = ? WHERE id = ?",
		},
	}

	// Чтение данных из Excel
	for _, table := range tables {
		rows, err := file.Rows(table.sheet)
		if err != nil {
			return fmt.Errorf("ошибка чтения листа %s: %w", table.sheet, err)
		}

		// Пропускаем первую строку (заголовки)
		rows.Next()

		// Подготовка к выполнению вставки или обновления данных
		for rowIndex := 2; rows.Next(); rowIndex++ { // начинаем с 2-й строки
			var values []interface{}

			// Получаем значения ячеек в строке по индексам
			for colIndex := 0; colIndex < len(table.headers); colIndex++ {
				cell, err := file.GetCellValue(table.sheet, fmt.Sprintf("%s%d", string('A'+colIndex), rowIndex))
				if err != nil {
					return fmt.Errorf("ошибка получения значения ячейки %s%d: %w", string('A'+colIndex), rowIndex, err)
				}

				// Преобразование данных в нужный тип
				if colIndex == 0 { // ID (предположим, что это целое число)
					intValue, err := strconv.Atoi(cell)
					if err == nil {
						values = append(values, intValue)
					} else {
						values = append(values, nil) // Если ошибка преобразования, передаем nil
					}
				} else if colIndex == 2 || colIndex == 3 || colIndex == 4 { // Цены, могут быть числами с плавающей точкой
					// Обрабатываем пустые строки как NULL
					if cell == "" {
						values = append(values, nil) // Передаем NULL, если ячейка пустая
					} else {
						floatValue, err := strconv.ParseFloat(cell, 64)
						if err == nil {
							values = append(values, floatValue)
						} else {
							values = append(values, nil) // Если ошибка преобразования, передаем NULL
						}
					}
				} else if colIndex == 7 { // Нужна мойка (логическое значение)
					boolValue := cell == "Да" // Например, если "Да", то TRUE
					values = append(values, boolValue)
				} else {
					values = append(values, cell) // Строковые данные передаем как есть
				}
			}

			// Подготовка запросов
			stmtSelect, err := e.db.Prepare(table.selectQuery)
			if err != nil {
				return fmt.Errorf("ошибка подготовки запроса SELECT для таблицы %s: %w", table.sheet, err)
			}
			defer stmtSelect.Close()

			var count int
			err = stmtSelect.QueryRow(values[0]).Scan(&count)
			if err != nil {
				return fmt.Errorf("ошибка выполнения запроса SELECT для таблицы %s: %w", table.sheet, err)
			}

			var stmt *sql.Stmt
			if count > 0 {
				// Обновление записи
				stmt, err = e.db.Prepare(table.update)
			} else {
				// Вставка новой записи
				stmt, err = e.db.Prepare(table.insert)
			}
			if err != nil {
				return fmt.Errorf("ошибка подготовки запроса для вставки или обновления в таблице %s: %w", table.sheet, err)
			}
			defer stmt.Close()

			_, err = stmt.Exec(values...)
			if err != nil {
				return fmt.Errorf("ошибка выполнения запроса для вставки или обновления в таблице %s: %w", table.sheet, err)
			}
		}
	}

	return nil
}
