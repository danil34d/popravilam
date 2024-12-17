package excel

import (
	"database/sql"
	"fmt"
	"github.com/xuri/excelize/v2"
	"os"
)

type Excel interface {
	GetDatabase() (string, error)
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

func (e *Excelimpl) GetDatabase() (string, error) {
	file := excelize.NewFile()

	// Экспортируем таблицу contractors
	contractorsSheet := "Contractors"
	file.NewSheet(contractorsSheet)
	rows, err := e.db.Query("SELECT id, name FROM contractors")
	if err != nil {
		return "", fmt.Errorf("ошибка запроса данных из таблицы contractors: %w", err)
	}
	defer rows.Close()

	file.SetSheetRow(contractorsSheet, "A1", &[]string{"ID", "Name"})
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

	// Экспортируем таблицу machines
	machinesSheet := "Machines"
	file.NewSheet(machinesSheet)
	rows, err = e.db.Query("SELECT id, number, contractor_id FROM machines")
	if err != nil {
		return "", fmt.Errorf("ошибка запроса данных из таблицы machines: %w", err)
	}
	defer rows.Close()

	file.SetSheetRow(machinesSheet, "A1", &[]string{"ID", "Number", "Contractor ID"})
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

	// Экспортируем таблицу price_lists
	priceListsSheet := "PriceLists"
	file.NewSheet(priceListsSheet)
	rows, err = e.db.Query("SELECT id, name, driver_price, dispatcher_price, price_per_cube, description, contractor_id FROM price_lists")
	if err != nil {
		return "", fmt.Errorf("ошибка запроса данных из таблицы price_lists: %w", err)
	}
	defer rows.Close()

	file.SetSheetRow(priceListsSheet, "A1", &[]string{"ID", "Name", "Driver Price", "Dispatcher Price", "Price Per Cube", "Description", "Contractor ID"})
	rowIndex = 2
	for rows.Next() {
		var id int
		var name string
		var driverPrice, dispatcherPrice, pricePerCube float64
		var description sql.NullString
		var contractorID sql.NullInt64
		if err := rows.Scan(&id, &name, &driverPrice, &dispatcherPrice, &pricePerCube, &description, &contractorID); err != nil {
			return "", fmt.Errorf("ошибка чтения данных из price_lists: %w", err)
		}
		file.SetSheetRow(priceListsSheet, fmt.Sprintf("A%d", rowIndex), &[]interface{}{id, name, driverPrice, dispatcherPrice, pricePerCube, description.String, contractorID.Int64})
		rowIndex++
	}

	// Экспортируем таблицу main_price_list
	mainPriceListSheet := "MainPriceList"
	file.NewSheet(mainPriceListSheet)
	rows, err = e.db.Query("SELECT id, name, driver_price, dispatcher_price, price_per_cube, description, is_washing_required FROM main_price_list")
	if err != nil {
		return "", fmt.Errorf("ошибка запроса данных из таблицы main_price_list: %w", err)
	}
	defer rows.Close()

	file.SetSheetRow(mainPriceListSheet, "A1", &[]string{"ID", "Name", "Driver Price", "Dispatcher Price", "Price Per Cube", "Description", "Is Washing Required"})
	rowIndex = 2
	for rows.Next() {
		var id int
		var name string
		var driverPrice, dispatcherPrice, pricePerCube float64
		var description sql.NullString
		var isWashingRequired sql.NullString
		if err := rows.Scan(&id, &name, &driverPrice, &dispatcherPrice, &pricePerCube, &description, &isWashingRequired); err != nil {
			return "", fmt.Errorf("ошибка чтения данных из main_price_list: %w", err)
		}
		file.SetSheetRow(mainPriceListSheet, fmt.Sprintf("A%d", rowIndex), &[]interface{}{id, name, driverPrice, dispatcherPrice, pricePerCube, description.String, isWashingRequired.String})
		rowIndex++
	}

	filePath := fmt.Sprintf("%s/database.xlsx", e.filedir)
	if err := file.SaveAs(filePath); err != nil {
		return "", fmt.Errorf("ошибка сохранения файла .xlsx: %w", err)
	}

	return filePath, nil
}

func (e *Excelimpl) ParseIntoDatabase(filePath string) error {
	file, err := excelize.OpenFile(filePath)
	if err != nil {
		return fmt.Errorf("ошибка открытия файла .xlsx: %w", err)
	}
	defer file.Close()

	// Импортируем данные в таблицу main_price_list
	if err := e.clearTable("main_price_list"); err != nil {
		return err
	}
	mainPriceListRows, err := file.GetRows("MainPriceList")
	if err != nil {
		return fmt.Errorf("ошибка чтения листа MainPriceList: %w", err)
	}
	for _, row := range mainPriceListRows[1:] { // Пропускаем заголовок
		if len(row) < 7 {
			continue
		}
		_, err := e.db.Exec(
			"INSERT INTO main_price_list (id, name, driver_price, dispatcher_price, price_per_cube, description, is_washing_required) VALUES (?, ?, ?, ?, ?, ?, ?)",
			row[0], row[1], row[2], row[3], row[4], row[5], row[6],
		)
		if err != nil {
			return fmt.Errorf("ошибка вставки данных в таблицу main_price_list: %w", err)
		}
	}

	return nil
}

func (e *Excelimpl) clearTable(tableName string) error {
	_, err := e.db.Exec(fmt.Sprintf("DELETE FROM %s", tableName))
	if err != nil {
		return fmt.Errorf("ошибка очистки таблицы %s: %w", tableName, err)
	}
	return nil
}
