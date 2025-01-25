package storage

import (
	"cmd/main.go/models"
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type Storage interface {
	// MainPriceList methods
	GetMainPriceList() ([]models.MainPriceList, error)
	FindMainPriceListByID(id int) (models.MainPriceList, error)
	CreateMainPriceList(mainPriceList *models.MainPriceList) error
	UpdateMainPriceList(mainPriceList *models.MainPriceList) error

	//GetAll
	GetAllCars() ([]models.Machine, error)
	GetAllPriceLists() ([]models.PriceList, error)
	GetAllMainPriceLists() ([]models.MainPriceList, error)
	GetAllContractors() ([]models.Contractor, error)

	//Save
	SaveContractors([]models.Contractor) error
	SaveMachines([]models.Machine) error
	SavePriceLists([]models.PriceList) error
	SaveMainPriceLists([]models.MainPriceList) error

	// Existing methods
	FindCar(car string) ([]models.PriceList, error)
	AddCar(car string, contractor string) error
	getContractorID(contractor string) (int, error)
	CreateContractor(contractor models.Contractor) (error, int)
	CreatePriceList(priceList *models.PriceList) error
	UpdatePriceList(priceList *models.PriceList) error
	FindPriceListByID(priceListID int) (models.PriceList, error)
	FindPriceListsByContractorID(contractorID int) ([]models.PriceList, error)
	FindContractorById(name string) (*models.Contractor, error)
	UpdateContractor(contractor *models.Contractor) error
	UpdateContractorName(contractorID int, newName string) error
	RemoveMachine(contractorID int, number string) error

	Close() error
}

type storage struct {
	db *sql.DB
}

// Получить все машины
func (s *storage) GetAllCars() ([]models.Machine, error) {
	var machines []models.Machine

	query := `SELECT id, number, contractor_id FROM machines`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all cars: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var machine models.Machine
		if err := rows.Scan(&machine.ID, &machine.Number, &machine.ContractorID); err != nil {
			return nil, fmt.Errorf("failed to scan machine: %w", err)
		}
		machines = append(machines, machine)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error occurred during row iteration: %w", err)
	}

	return machines, nil
}

// Получить все прайс-листы
func (s *storage) GetAllPriceLists() ([]models.PriceList, error) {
	var priceLists []models.PriceList

	query := `SELECT id, name, driver_price, dispatcher_price, driver_price_per_cube, dispatcher_price_per_cube, description, contractor_id FROM price_lists`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all price lists: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var priceList models.PriceList
		if err := rows.Scan(&priceList.ID, &priceList.Name, &priceList.DriverPrice, &priceList.DispatcherPrice, &priceList.DriverPricePerCube, &priceList.DispatcherPricePerCube, &priceList.Description, &priceList.ContractorID); err != nil {
			return nil, fmt.Errorf("failed to scan price list: %w", err)
		}
		priceLists = append(priceLists, priceList)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error occurred during row iteration: %w", err)
	}

	return priceLists, nil
}

// Получить все записи из main_price_list
func (s *storage) GetAllMainPriceLists() ([]models.MainPriceList, error) {
	var mainPriceLists []models.MainPriceList

	query := `SELECT id, name, driver_price, dispatcher_price, driver_price_per_cube, dispatcher_price_per_cube, description, is_washing_required FROM main_price_list`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all main price lists: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var mainPriceList models.MainPriceList
		if err := rows.Scan(&mainPriceList.ID, &mainPriceList.Name, &mainPriceList.DriverPrice, &mainPriceList.DispatcherPrice, &mainPriceList.DriverPricePerCube, &mainPriceList.DriverPricePerCube, &mainPriceList.Description, &mainPriceList.IsWashingRequired); err != nil {
			return nil, fmt.Errorf("failed to scan main price list: %w", err)
		}
		mainPriceLists = append(mainPriceLists, mainPriceList)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error occurred during row iteration: %w", err)
	}

	return mainPriceLists, nil
}

// Получить все подрядчиков
func (s *storage) GetAllContractors() ([]models.Contractor, error) {
	var contractors []models.Contractor

	query := `SELECT id, name FROM contractors`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all contractors: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var contractor models.Contractor
		if err := rows.Scan(&contractor.ID, &contractor.Name); err != nil {
			return nil, fmt.Errorf("failed to scan contractor: %w", err)
		}
		contractors = append(contractors, contractor)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error occurred during row iteration: %w", err)
	}

	return contractors, nil
}

func (s *storage) GetMainPriceList() ([]models.MainPriceList, error) {
	rows, err := s.db.Query("SELECT id, name, driver_price, dispatcher_price, description, is_washing_required FROM main_price_list")
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer rows.Close()

	var mainPriceLists []models.MainPriceList
	for rows.Next() {
		var mainPriceList models.MainPriceList
		err := rows.Scan(&mainPriceList.ID, &mainPriceList.Name, &mainPriceList.DriverPrice, &mainPriceList.DispatcherPrice, &mainPriceList.Description, &mainPriceList.IsWashingRequired)
		if err != nil {
			return nil, fmt.Errorf("ошибка считывания строки: %w", err)
		}
		mainPriceLists = append(mainPriceLists, mainPriceList)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка обработки результата: %w", err)
	}

	log.Printf("Получено %d строк из main_price_list", len(mainPriceLists))
	return mainPriceLists, nil
}

func (s *storage) CreateContractor(contractor models.Contractor) (error, int) {
	result, err := s.db.Exec("INSERT INTO contractors (name) VALUES (?)", contractor.Name)
	id, _ := result.LastInsertId()
	return err, int(id)
}

func (s *storage) FindPriceListByID(priceListID int) (models.PriceList, error) {
	var priceList models.PriceList
	// Обновляем запрос, чтобы не стягивать цены за куб
	err := s.db.QueryRow("SELECT id, name, driver_price, dispatcher_price, description, contractor_id FROM price_lists WHERE id =?", priceListID).
		Scan(&priceList.ID, &priceList.Name, &priceList.DriverPrice, &priceList.DispatcherPrice, &priceList.Description, &priceList.ContractorID)
	if err == sql.ErrNoRows {
		return priceList, fmt.Errorf("price list with id %d not found", priceListID)
	} else if err != nil {
		return priceList, err
	}
	return priceList, nil
}

// Close закрывает подключение к базе данных
func (s *storage) Close() error {
	return s.db.Close()
}

func (s *storage) getContractorID(contractor string) (int, error) {
	var id int
	err := s.db.QueryRow("SELECT id FROM contractors WHERE name = ?", contractor).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			// Если контрагент не найден, возвращаем ошибку
			return 0, fmt.Errorf("contractor with name '%s' not found", contractor)
		}
		// Если произошла другая ошибка
		return 0, err
	}
	return id, nil
}

// NewStorage создает новое подключение к SQLite и создает файл базы данных, если он не существует
func NewStorage(dbPath string) (Storage, *sql.DB, error) {
	// Создаём директорию, если её нет
	dir := filepath.Dir(dbPath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return nil, nil, fmt.Errorf("не удалось создать директорию %s: %v", dir, err)
		}
	}

	// Проверяем, существует ли файл базы данных
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		// Если файл не существует, создаем его
		file, err := os.Create(dbPath)
		if err != nil {
			return nil, nil, fmt.Errorf("не удалось создать файл базы данных %s: %v", dbPath, err)
		}
		file.Close()
	}

	// Подключаемся к базе данных
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, nil, fmt.Errorf("не удалось подключиться к базе данных: %v", err)
	}

	// Инициализируем схему базы данных
	err = (&storage{db: db}).InitSchema()
	if err != nil {
		return nil, nil, fmt.Errorf("ошибка инициализации схемы базы данных: %v", err)
	}

	return &storage{db: db}, db, nil
}
func (s *storage) SaveContractors(contractors []models.Contractor) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO contractors (id, name) 
		VALUES ((SELECT id FROM contractors WHERE name = ?), ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare insert/replace contractor statement: %w", err)
	}
	defer stmt.Close()

	for _, contractor := range contractors {
		_, err := stmt.Exec(contractor.Name, contractor.Name)
		if err != nil {
			return fmt.Errorf("failed to insert/replace contractor: %w", err)
		}
	}

	return tx.Commit()
}

func (s *storage) SaveMachines(machines []models.Machine) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO machines (id, number, contractor_id) 
		VALUES ((SELECT id FROM machines WHERE number = ?), ?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare insert/replace machine statement: %w", err)
	}
	defer stmt.Close()

	for _, machine := range machines {
		_, err := stmt.Exec(machine.Number, machine.Number, machine.ContractorID)
		if err != nil {
			return fmt.Errorf("failed to insert/replace machine: %w", err)
		}
	}

	return tx.Commit()
}

func (s *storage) SavePriceLists(priceLists []models.PriceList) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO price_lists (id, name, driver_price, dispatcher_price, driver_price_per_cube, dispatcher_price_per_cube, description, contractor_id) 
		VALUES ((SELECT id FROM price_lists WHERE name = ? AND contractor_id = ?), ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare insert/replace price list statement: %w", err)
	}
	defer stmt.Close()

	for _, priceList := range priceLists {
		_, err := stmt.Exec(priceList.Name, priceList.ContractorID, priceList.Name, priceList.DriverPrice, priceList.DispatcherPrice, priceList.DriverPricePerCube, priceList.DispatcherPricePerCube, priceList.Description, priceList.ContractorID)
		if err != nil {
			return fmt.Errorf("failed to insert/replace price list: %w", err)
		}
	}

	return tx.Commit()
}
func (s *storage) SaveMainPriceLists(lists []models.MainPriceList) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO main_price_list (
			name, driver_price, dispatcher_price, driver_price_per_cube, dispatcher_price_per_cube, description, is_washing_required
		) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			driver_price = excluded.driver_price,
			dispatcher_price = excluded.dispatcher_price,
			driver_price_per_cube = excluded.driver_price_per_cube,
			dispatcher_price_per_cube = excluded.dispatcher_price_per_cube,
			description = excluded.description,
			is_washing_required = excluded.is_washing_required
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare insert/update main price list statement: %w", err)
	}
	defer stmt.Close()

	for _, list := range lists {
		_, err := stmt.Exec(
			list.Name,
			list.DriverPrice,
			list.DispatcherPrice,
			list.DriverPricePerCube,
			list.DispatcherPricePerCube,
			list.Description,
			list.IsWashingRequired,
		)
		if err != nil {
			return fmt.Errorf("failed to insert/update main price list: %w", err)
		}
	}

	return tx.Commit()
}

func (s *storage) AddCar(car string, contractorID string) error {
	_, err := s.db.Exec("INSERT INTO machines (number, contractor_id) VALUES (?,?)", car, contractorID)
	return err
}
func (s *storage) FindCar(number string) ([]models.PriceList, error) {
	number = strings.ToLower(number)

	// Найдём контрагента по номеру машины
	query := `
SELECT c.id, c.name
FROM machines m
JOIN contractors c ON m.contractor_id = c.id
WHERE LOWER(m.number) = ?
	`
	contractor := &models.Contractor{}
	row := s.db.QueryRow(query, number)

	if err := row.Scan(&contractor.ID, &contractor.Name); err != nil {
		if err == sql.ErrNoRows {
			// Возвращаем осмысленную ошибку
			return nil, fmt.Errorf("Car not found")
		}
		return nil, err
	}

	// Теперь ищем все прайслисты для этого контрагента без цен за куб
	priceListQuery := `
SELECT id, name, driver_price, dispatcher_price, description, contractor_id
FROM price_lists
WHERE contractor_id = ?
	`
	rows, err := s.db.Query(priceListQuery, contractor.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var priceLists []models.PriceList
	for rows.Next() {
		priceList := models.PriceList{}
		if err := rows.Scan(&priceList.ID, &priceList.Name, &priceList.DriverPrice, &priceList.DispatcherPrice, &priceList.Description, &priceList.ContractorID); err != nil {
			return nil, err
		}
		priceLists = append(priceLists, priceList)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return priceLists, nil
}

// InitSchema инициализирует схему базы данных
func (s *storage) InitSchema() error {
	schema := `
-- Создание таблицы contractors
CREATE TABLE IF NOT EXISTS contractors (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE
);

-- Создание таблицы machines
CREATE TABLE IF NOT EXISTS machines (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	number TEXT NOT NULL UNIQUE,
	contractor_id INTEGER NOT NULL,
	FOREIGN KEY (contractor_id) REFERENCES contractors (id)
);

-- Создание таблицы price_lists с добавленными колонками для цен за куб
CREATE TABLE IF NOT EXISTS price_lists (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	driver_price REAL NOT NULL,
	dispatcher_price REAL NOT NULL,
	driver_price_per_cube REAL,  -- Новая колонка для цены за куб водителя
	dispatcher_price_per_cube REAL,  -- Новая колонка для цены за куб диспетчера
	description TEXT,
	contractor_id INTEGER,
	FOREIGN KEY (contractor_id) REFERENCES contractors (id)
);

-- Создание таблицы main_price_list с добавленными колонками для цен за куб
CREATE TABLE IF NOT EXISTS main_price_list (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE,
	driver_price REAL NOT NULL,
	dispatcher_price REAL NOT NULL,
	driver_price_per_cube REAL,  -- Новая колонка для цены за куб водителя
	dispatcher_price_per_cube REAL,  -- Новая колонка для цены за куб диспетчера
	description TEXT,
	is_washing_required TEXT
);

	`

	_, err := s.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("ошибка инициализации схемы базы данных: %w", err)
	}

	return nil
}

// FindMainPriceListByID — метод для поиска записи в main_price_list по ID
func (s *storage) FindMainPriceListByID(id int) (models.MainPriceList, error) {
	var mainPriceList models.MainPriceList
	err := s.db.QueryRow("SELECT id, name, driver_price, dispatcher_price, description, is_washing_required FROM main_price_list WHERE id = ?", id).
		Scan(&mainPriceList.ID, &mainPriceList.Name, &mainPriceList.DriverPrice, &mainPriceList.DispatcherPrice, &mainPriceList.Description, &mainPriceList.IsWashingRequired)
	if err == sql.ErrNoRows {
		return mainPriceList, fmt.Errorf("main price list with id %d not found", id)
	} else if err != nil {
		return mainPriceList, err
	}
	return mainPriceList, nil
}

// FindAllMainPriceLists — метод для поиска всех записей в main_price_list
func (s *storage) FindAllMainPriceLists() ([]models.MainPriceList, error) {
	rows, err := s.db.Query("SELECT id, name, driver_price, dispatcher_price, description, is_washing_required FROM main_price_list")
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer rows.Close()

	var mainPriceLists []models.MainPriceList
	for rows.Next() {
		var mainPriceList models.MainPriceList
		err := rows.Scan(&mainPriceList.ID, &mainPriceList.Name, &mainPriceList.DriverPrice, &mainPriceList.DispatcherPrice, &mainPriceList.Description, &mainPriceList.IsWashingRequired)
		if err != nil {
			return nil, fmt.Errorf("ошибка считывания строки: %w", err)
		}
		mainPriceLists = append(mainPriceLists, mainPriceList)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка обработки результата: %w", err)
	}

	return mainPriceLists, nil
}

// CreateMainPriceList — метод для добавления новой записи в main_price_list
func (s *storage) CreateMainPriceList(mainPriceList *models.MainPriceList) error {
	_, err := s.db.Exec(
		"INSERT INTO main_price_list (name, driver_price, dispatcher_price, description, is_washing_required) VALUES (?, ?, ?, ?, ?)",
		mainPriceList.Name, mainPriceList.DriverPrice, mainPriceList.DispatcherPrice, mainPriceList.Description, mainPriceList.IsWashingRequired,
	)
	return err
}

// UpdateMainPriceList — метод для обновления записи в main_price_list
func (s *storage) UpdateMainPriceList(mainPriceList *models.MainPriceList) error {
	_, err := s.db.Exec(
		"UPDATE main_price_list SET name = ?, driver_price = ?, dispatcher_price = ?, description = ?, is_washing_required = ? WHERE id = ?",
		mainPriceList.Name, mainPriceList.DriverPrice, mainPriceList.DispatcherPrice, mainPriceList.Description, mainPriceList.IsWashingRequired, mainPriceList.ID,
	)
	return err
}

// RemoveMainPriceList — метод для удаления записи из main_price_list
func (s *storage) RemoveMainPriceList(id int) error {
	_, err := s.db.Exec("DELETE FROM main_price_list WHERE id = ?", id)
	return err
}

// PriceLists
func (s *storage) CreatePriceList(priceList *models.PriceList) error {
	// Вычисляем цены за куб (например, делим на 30, но это можно адаптировать)
	priceList.DriverPricePerCube = int(priceList.DriverPrice / 30)
	priceList.DispatcherPricePerCube = int(priceList.DispatcherPrice / 30)

	// Добавляем прайс-лист в базу данных
	_, err := s.db.Exec(
		"INSERT INTO price_lists (name, driver_price, dispatcher_price, driver_price_per_cube, dispatcher_price_per_cube, description, contractor_id) VALUES (?, ?, ?, ?, ?, ?, ?)",
		priceList.Name, priceList.DriverPrice, priceList.DispatcherPrice, priceList.DriverPricePerCube, priceList.DispatcherPricePerCube, priceList.Description, priceList.ContractorID,
	)
	return err
}

func (s *storage) UpdatePriceList(priceList *models.PriceList) error {
	// Пересчитываем цены за куб, если были изменены соответствующие цены
	priceList.DriverPricePerCube = int(priceList.DriverPrice / 30)
	priceList.DispatcherPricePerCube = int(priceList.DispatcherPrice / 30)

	// Обновляем прайс-лист в базе данных
	_, err := s.db.Exec(
		"UPDATE price_lists SET name = ?, driver_price = ?, dispatcher_price = ?, driver_price_per_cube = ?, dispatcher_price_per_cube = ?, description = ?, contractor_id = ? WHERE id = ?",
		priceList.Name, priceList.DriverPrice, priceList.DispatcherPrice, priceList.DriverPricePerCube, priceList.DispatcherPricePerCube, priceList.Description, priceList.ContractorID, priceList.ID,
	)
	return err
}

func (s *storage) FindPriceListByName(name string) (*models.PriceList, error) {
	query := `
SELECT id, name, driver_price, dispatcher_price,description, contractor_id
FROM price_lists
WHERE name = ?
	`
	priceList := &models.PriceList{}
	row := s.db.QueryRow(query, name)
	if err := row.Scan(&priceList.ID, &priceList.Name, &priceList.DriverPrice, &priceList.DispatcherPrice, &priceList.Description, &priceList.ContractorID); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return priceList, nil
}

// FindPriceListsByContractorID — метод для поиска прайс-листов по ID контрагента
func (s *storage) FindPriceListsByContractorID(contractorID int) ([]models.PriceList, error) {
	query := `
		SELECT id, name, driver_price, dispatcher_price, description, contractor_id
		FROM price_lists
		WHERE contractor_id = ?`

	rows, err := s.db.Query(query, contractorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var priceLists []models.PriceList
	for rows.Next() {
		var priceList models.PriceList
		if err := rows.Scan(&priceList.ID, &priceList.Name, &priceList.DriverPrice, &priceList.DispatcherPrice, &priceList.Description, &priceList.ContractorID); err != nil {
			return nil, err
		}
		priceLists = append(priceLists, priceList)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return priceLists, nil
}

// Contractors
func (s *storage) FindContractorByName(name string) (*models.Contractor, error) {
	query := `SELECT id, name FROM contractors WHERE name = ?`
	contractor := &models.Contractor{}
	row := s.db.QueryRow(query, name)
	if err := row.Scan(&contractor.ID, &contractor.Name); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return contractor, nil
}

func (s *storage) FindContractorById(id string) (*models.Contractor, error) {
	query := `SELECT id, name FROM contractors WHERE id = ?`
	contractor := &models.Contractor{}
	row := s.db.QueryRow(query, id)

	// Логируем запрос для отладки
	log.Printf("Executing query: %s with id %s", query, id)

	if err := row.Scan(&contractor.ID, &contractor.Name); err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("Contractor not found")
		}
		log.Printf("Error scanning row: %v", err) // Логируем ошибку
		return nil, err
	}
	return contractor, nil
}

func (s *storage) UpdateContractor(contractor *models.Contractor) error {
	_, err := s.db.Exec(`UPDATE contractors SET name = ? WHERE id = ?`, contractor.Name, contractor.ID)
	return err
}

func (s *storage) FindPriceListForContractor(contractorID int64) ([]*models.PriceList, error) {
	query := `
SELECT id, name, driver_price, dispatcher_price, description, contractor_id
FROM price_lists
WHERE contractor_id = ?
	`
	rows, err := s.db.Query(query, contractorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var priceLists []*models.PriceList
	for rows.Next() {
		priceList := &models.PriceList{}
		if err := rows.Scan(&priceList.ID, &priceList.Name, &priceList.DriverPrice, &priceList.DispatcherPrice, &priceList.Description, &priceList.ContractorID); err != nil {
			return nil, err
		}
		priceLists = append(priceLists, priceList)
	}
	return priceLists, nil
}

// Метод обновления имени контрагента в хранилище
func (s *storage) UpdateContractorName(contractorID int, newName string) error {
	_, err := s.db.Exec("UPDATE contractors SET name = ? WHERE id = ?", newName, contractorID)
	return err
}
func (s *storage) RemoveMachine(contractorID int, number string) error {
	_, err := s.db.Exec("DELETE FROM machines WHERE contractor_id = ? AND number = ?", contractorID, number)
	return err
}
