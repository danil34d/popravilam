package excel

import (
	"cmd/main.go/models"
	"fmt"
	"strconv"

	"github.com/xuri/excelize/v2"

	"cmd/main.go/internal/storage"
)

type Excel interface {
	CreateExcelFromDB() (string, error)
	ParseExcelIntoDB(filePath string) error
	GetDatabase() (string, error)
	ParseIntoDatabase(filePath string) error
}

type ExcelImpl struct {
	storage storage.Storage
	filedir string
}

func NewExcelimpl(storage storage.Storage, filedir string) *ExcelImpl {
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
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("Aф%d", i+2), m.ID)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("B%d", i+2), m.Name)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("C%d", i+2), m.DriverPrice)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("D%d", i+2), m.DispatcherPrice)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("E%d", i+2), m.DriverPricePerCube)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("F%d", i+2), m.DispatcherPricePerCube)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("G%d", i+2), m.Description)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("H%d", i+2), m.IsWashingRequired)
	}

	filePath := fmt.Sprintf("%s/database_export.xlsx", e.filedir)
	if err := f.SaveAs(filePath); err != nil {
		return "", err
	}

	return filePath, nil
}

func (e *ExcelImpl) ParseExcelIntoDB(filePath string) error {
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
	if err := e.storage.SaveContractors(contractors); err != nil {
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
	if err := e.storage.SaveMachines(machines); err != nil {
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
	if err := e.storage.SavePriceLists(priceLists); err != nil {
		return err
	}

	// Parse main price list
	rows, err = f.GetRows("Основной прайс-лист")
	if err != nil {
		return fmt.Errorf("failed to get rows from Основной прайс-лист sheet: %w", err)
	}
	for i, row := range rows {
		if i == 0 {
			continue // Skip header
		}
		id, _ := strconv.ParseInt(row[0], 10, 64)
		driverPrice, _ := strconv.ParseFloat(row[2], 64)
		dispatcherPrice, _ := strconv.ParseFloat(row[3], 64)
		driverPricePerCube, _ := strconv.Atoi(row[4])
		dispatcherPricePerCube, _ := strconv.Atoi(row[5])
		description := row[6]
		isWashingRequired := row[7]

		mainPriceList := models.MainPriceList{
			ID:                     id,
			Name:                   row[1],
			DriverPrice:            driverPrice,
			DispatcherPrice:        dispatcherPrice,
			DriverPricePerCube:     driverPricePerCube,
			DispatcherPricePerCube: dispatcherPricePerCube,
			Description:            &description,
			IsWashingRequired:      &isWashingRequired,
		}

		if id == 0 {
			if err := e.storage.CreateMainPriceList(&mainPriceList); err != nil {
				return fmt.Errorf("failed to create main price list: %w", err)
			}
		} else {
			if err := e.storage.UpdateMainPriceList(&mainPriceList); err != nil {
				return fmt.Errorf("failed to update main price list: %w", err)
			}
		}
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
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("G%d", i+2), m.Description)
		f.SetCellValue("Основной прайс-лист", fmt.Sprintf("H%d", i+2), m.IsWashingRequired)
	}

	filePath := fmt.Sprintf("%s/database_export.xlsx", e.filedir)
	if err := f.SaveAs(filePath); err != nil {
		return "", err
	}

	return filePath, nil
}
func (e *ExcelImpl) ParseIntoDatabase(filePath string) error {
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
	if err := e.storage.SaveContractors(contractors); err != nil {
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
	if err := e.storage.SaveMachines(machines); err != nil {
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
	if err := e.storage.SavePriceLists(priceLists); err != nil {
		return err
	}

	// Parse main price list
	rows, _ = f.GetRows("Основной прайс-лист")
	var mainPriceLists []models.MainPriceList
	for i, row := range rows {
		if i == 0 {
			continue // Skip header
		}
		driverPrice, _ := strconv.ParseFloat(row[2], 64)
		dispatcherPrice, _ := strconv.ParseFloat(row[3], 64)
		driverPricePerCube, _ := strconv.ParseFloat(row[4], 64)
		dispatcherPricePerCube, _ := strconv.ParseFloat(row[5], 64)
		mainPriceLists = append(mainPriceLists, models.MainPriceList{
			Name:                   row[1],
			DriverPrice:            driverPrice,
			DispatcherPrice:        dispatcherPrice,
			DriverPricePerCube:     int(driverPricePerCube),
			DispatcherPricePerCube: int(dispatcherPricePerCube),
			Description:            &row[6],
			IsWashingRequired:      &row[7],
		})
	}
	if err := e.storage.SaveMainPriceLists(mainPriceLists); err != nil {
		return err
	}

	return nil
}
