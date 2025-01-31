package excel

import (
	"cmd/main.go/models"
	"fmt"
	"strconv"

	"cmd/main.go/internal/storage"
	"github.com/xuri/excelize/v2"
)

type Excel interface {
	CreateExcelFromDB() (string, error)
	ParseExcelIntoDB(filePath string) error
	GetDatabase() (string, error)
}

type ExcelImpl struct {
	storage storage.Storage
	filedir string
}

func NewExcelImpl(storage storage.Storage, filedir string) *ExcelImpl {
	return &ExcelImpl{storage: storage, filedir: filedir}
}

func (e *ExcelImpl) CreateExcelFromDB() (string, error) {
	f := excelize.NewFile()

	// Create sheets
	f.NewSheet("Контрагенты")
	f.NewSheet("Машины")
	f.NewSheet("Прайс-листы")
	f.NewSheet("Основной прайс-лист")

	// Set headers
	headers := map[string][]string{
		"Контрагенты":         {"ID", "Название"},
		"Машины":              {"ID", "Номер", "ID Контрагента"},
		"Прайс-листы":         {"ID", "Название", "Цена для водителя", "Цена для диспетчера", "Цена за куб для водителя", "Цена за куб для диспетчера", "Описание", "ID Контрагента"},
		"Основной прайс-лист": {"ID", "Название", "Цена для водителя", "Цена для диспетчера", "Цена за куб для водителя", "Цена за куб для диспетчера", "Описание", "Требуется мойка"},
	}

	for sheet, header := range headers {
		for i, h := range header {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(sheet, cell, h)
		}
	}

	// Fill data
	contractors, _ := e.storage.GetAllContractors()
	machines, _ := e.storage.GetAllCars()
	priceLists, _ := e.storage.GetAllPriceLists()
	mainPriceLists, err := e.storage.GetAllMainPriceLists()
	if err != nil {
		return "", fmt.Errorf("failed to get main price lists: %w", err)
	}

	for i, c := range contractors {
		f.SetCellValue("Контрагенты", fmt.Sprintf("A%d", i+2), c.ID)
		f.SetCellValue("Контрагенты", fmt.Sprintf("B%d", i+2), c.Name)
	}

	for i, m := range machines {
		f.SetCellValue("Машины", fmt.Sprintf("A%d", i+2), m.ID)
		f.SetCellValue("Машины", fmt.Sprintf("B%d", i+2), m.Number)
		f.SetCellValue("Машины", fmt.Sprintf("C%d", i+2), m.ContractorID)
	}

	for i, p := range priceLists {
		f.SetCellValue("Прайс-листы", fmt.Sprintf("A%d", i+2), p.ID)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("B%d", i+2), p.Name)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("C%d", i+2), p.DriverPrice)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("D%d", i+2), p.DispatcherPrice)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("E%d", i+2), p.DriverPricePerCube)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("F%d", i+2), p.DispatcherPricePerCube)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("G%d", i+2), p.Description)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("H%d", i+2), p.ContractorID)
	}

	for i, m := range mainPriceLists {
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("A%d", i+2), m.ID)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("B%d", i+2), m.Name)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("C%d", i+2), m.DriverPrice)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("D%d", i+2), m.DispatcherPrice)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("E%d", i+2), m.DriverPricePerCube)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("F%d", i+2), m.DispatcherPricePerCube)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("G%d", i+2), stringPtrToString(m.Description))
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("H%d", i+2), stringPtrToString(m.IsWashingRequired))
	}

	filePath := fmt.Sprintf("%s/database_export.xlsx", e.filedir)
	if err := f.SaveAs(filePath); err != nil {
		return "", err
	}
	return filePath, nil
}

func (e *ExcelImpl) ParseExcelIntoDB(filePath string) error {
	err := ValidateExcelFile(filePath)
	if err != nil {
		return err
	}
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	// Parse contractors
	rows, _ := f.GetRows("Контрагенты")
	var contractors []models.Contractor
	for i, row := range rows {
		if i == 0 {
			continue // Skip header
		}
		id, _ := strconv.ParseInt(row[0], 10, 64)
		contractors = append(contractors, models.Contractor{ID: id, Name: row[1]})
	}
	if err := e.storage.UpdateOrCreateContractors(contractors); err != nil {
		return err
	}

	// Parse machines
	rows, _ = f.GetRows("Машины")
	var machines []models.Machine
	for i, row := range rows {
		if i == 0 {
			continue // Skip header
		}
		id, _ := strconv.ParseInt(row[0], 10, 64)
		contractorID, _ := strconv.ParseInt(row[2], 10, 64)
		machines = append(machines, models.Machine{ID: id, Number: row[1], ContractorID: contractorID})
	}
	if err := e.storage.UpdateOrCreateMachines(machines); err != nil {
		return err
	}

	// Parse price lists
	rows, _ = f.GetRows("Прайс-листы")
	var priceLists []models.PriceList
	for i, row := range rows {
		if i == 0 {
			continue // Skip header
		}
		id, _ := strconv.ParseInt(row[0], 10, 64)
		driverPrice, _ := strconv.ParseFloat(row[2], 64)
		dispatcherPrice, _ := strconv.ParseFloat(row[3], 64)
		contractorID, _ := strconv.ParseInt(row[7], 10, 64)
		priceLists = append(priceLists, models.PriceList{
			ID:                     id,
			Name:                   row[1],
			DriverPrice:            driverPrice,
			DispatcherPrice:        dispatcherPrice,
			DriverPricePerCube:     int(driverPrice / 30),
			DispatcherPricePerCube: int(dispatcherPrice / 30),
			Description:            row[6],
			ContractorID:           contractorID,
		})
	}
	if err := e.storage.UpdateOrCreatePriceLists(priceLists); err != nil {
		return err
	}

	// Parse main price list
	rows, err = f.GetRows("Основной прайс-лист")
	if err != nil {
		return fmt.Errorf("failed to get rows from Основной прайс-лист sheet: %w", err)
	}

	var mainPriceLists []models.MainPriceList
	for i, row := range rows {
		if i == 0 {
			continue // Skip header
		}
		id, _ := strconv.ParseInt(row[0], 10, 64)
		driverPrice, _ := strconv.ParseFloat(row[2], 64)
		dispatcherPrice, _ := strconv.ParseFloat(row[3], 64)
		driverPricePerCube, _ := strconv.ParseFloat(row[4], 64)
		dispatcherPricePerCube, _ := strconv.ParseFloat(row[5], 64)
		description := row[6]
		isWashingRequired := row[7]

		mainPriceLists = append(mainPriceLists, models.MainPriceList{
			ID:                     id,
			Name:                   row[1],
			DriverPrice:            driverPrice,
			DispatcherPrice:        dispatcherPrice,
			DriverPricePerCube:     int(driverPricePerCube) / 30,
			DispatcherPricePerCube: int(dispatcherPricePerCube) / 30,
			Description:            &description,
			IsWashingRequired:      &isWashingRequired,
		})
	}

	if err := e.storage.UpdateOrCreateMainPriceLists(mainPriceLists); err != nil {
		return fmt.Errorf("failed to save main price lists: %w", err)
	}

	return nil
}

func (e *ExcelImpl) GetDatabase() (string, error) {
	f := excelize.NewFile()

	// Create sheets
	f.NewSheet("Контрагенты")
	f.NewSheet("Машины")
	f.NewSheet("Прайс-листы")
	f.NewSheet("Основной прайс-лист")

	// Set headers
	headers := map[string][]string{
		"Контрагенты":         {"ID", "Название"},
		"Машины":              {"ID", "Номер", "ID Контрагента"},
		"Прайс-листы":         {"ID", "Название", "Цена для водителя", "Цена для диспетчера", "Цена за куб для водителя", "Цена за куб для диспетчера", "Описание", "ID Контрагента"},
		"Основной прайс-лист": {"ID", "Название", "Цена для водителя", "Цена для диспетчера", "Цена за куб для водителя", "Цена за куб для диспетчера", "Описание", "Требуется мойка"},
	}

	for sheet, header := range headers {
		for i, h := range header {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(sheet, cell, h)
		}
	}

	// Fill data
	contractors, _ := e.storage.GetAllContractors()
	machines, _ := e.storage.GetAllCars()
	priceLists, _ := e.storage.GetAllPriceLists()
	mainPriceLists, err := e.storage.GetAllMainPriceLists()
	if err != nil {
		return "", fmt.Errorf("failed to get main price lists: %w", err)
	}

	for i, c := range contractors {
		f.SetCellValue("Контрагенты", fmt.Sprintf("A%d", i+2), c.ID)
		f.SetCellValue("Контрагенты", fmt.Sprintf("B%d", i+2), c.Name)
	}

	for i, m := range machines {
		f.SetCellValue("Машины", fmt.Sprintf("A%d", i+2), m.ID)
		f.SetCellValue("Машины", fmt.Sprintf("B%d", i+2), m.Number)
		f.SetCellValue("Машины", fmt.Sprintf("C%d", i+2), m.ContractorID)
	}

	for i, p := range priceLists {
		f.SetCellValue("Прайс-листы", fmt.Sprintf("A%d", i+2), p.ID)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("B%d", i+2), p.Name)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("C%d", i+2), p.DriverPrice)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("D%d", i+2), p.DispatcherPrice)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("E%d", i+2), p.DriverPricePerCube)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("F%d", i+2), p.DispatcherPricePerCube)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("G%d", i+2), p.Description)
		f.SetCellValue("Прайс-листы", fmt.Sprintf("H%d", i+2), p.ContractorID)
	}

	for i, m := range mainPriceLists {
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("A%d", i+2), m.ID)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("B%d", i+2), m.Name)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("C%d", i+2), m.DriverPrice)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("D%d", i+2), m.DispatcherPrice)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("E%d", i+2), m.DriverPricePerCube)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("F%d", i+2), m.DispatcherPricePerCube)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("G%d", i+2), stringPtrToString(m.Description))
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("H%d", i+2), stringPtrToString(m.IsWashingRequired))
	}

	filePath := fmt.Sprintf("%s/database_export.xlsx", e.filedir)
	if err := f.SaveAs(filePath); err != nil {
		return "", err
	}

	return filePath, nil
}

// Helper function to convert *string to string
func stringPtrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ValidateExcelFile(filePath string) error {
	// Открытие файла
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return fmt.Errorf("Не удалось открыть Excel-файл: %w", err)
	}
	defer f.Close()

	// Определение необходимых листов и их заголовков
	requiredSheets := map[string][]string{
		"Контрагенты":         {"ID", "Название"},
		"Машины":              {"ID", "Номер", "ID Контрагента"},
		"Прайс-листы":         {"ID", "Название", "Цена для водителя", "Цена для диспетчера", "Цена за куб для водителя", "Цена за куб для диспетчера", "Описание", "ID Контрагента"},
		"Основной прайс-лист": {"ID", "Название", "Цена для водителя", "Цена для диспетчера", "Цена за куб для водителя", "Цена за куб для диспетчера", "Описание", "Требуется мойка"},
	}

	// Проверка наличия каждого листа и соответствия заголовков
	for sheet, headers := range requiredSheets {
		rows, err := f.GetRows(sheet)
		if err != nil {
			return fmt.Errorf("Лист '%s' отсутствует или не может быть прочитан: %w", sheet, err)
		}

		if len(rows) == 0 {
			return fmt.Errorf("Лист '%s' пустой", sheet)
		}

		// Проверка заголовков
		for i, header := range headers {
			if len(rows[0]) <= i || rows[0][i] != header {
				return fmt.Errorf("Лист '%s' имеет некорректный заголовок в колонке %d: ожидается '%s', получено '%s'", sheet, i+1, header, rows[0][i])
			}
		}
	}

	// Проверка данных в строках
	for sheet, headers := range requiredSheets {
		rows, _ := f.GetRows(sheet)
		for i, row := range rows[1:] { // Пропускаем первую строку с заголовками
			if len(row) < len(headers) {
				return fmt.Errorf("Лист '%s', строка %d: недостаточно колонок, ожидается %d, получено %d", sheet, i+2, len(headers), len(row))
			}

			// Пример валидации отдельных колонок
			if sheet == "Контрагенты" {
				if row[0] == "" || row[1] == "" {
					return fmt.Errorf("Лист '%s', строка %d: ID или Название пустые", sheet, i+2)
				}
			} else if sheet == "Машины" {
				if row[0] == "" || row[1] == "" || row[2] == "" {
					return fmt.Errorf("Лист '%s', строка %d: ID, Номер или ID Контрагента пустые", sheet, i+2)
				}
			}
		}
	}

	return nil
}
