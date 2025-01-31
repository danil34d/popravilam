package storage

import (
	"cmd/main.go/models"
	"fmt"
	"strings"
)

func (s *storage) UpdateOrCreateContractors(contractors []models.Contractor) error {
	tx, err := s.db.Begin() // Открываем транзакцию
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p) // Пробрасываем панику дальше
		} else if err != nil {
			tx.Rollback() // Откатываем транзакцию при ошибке
		} else {
			err = tx.Commit() // Фиксируем транзакцию при успехе
		}
	}()

	// Удаляем старые данные
	_, err = tx.Exec("DELETE FROM contractors")
	if err != nil {
		return fmt.Errorf("failed to delete contractors: %w", err)
	}

	// Вставляем новые данные
	stmt, err := tx.Prepare("INSERT INTO contractors (id, name) VALUES (?, ?)")
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, contractor := range contractors {
		_, err := stmt.Exec(contractor.ID, contractor.Name)
		if err != nil {
			return fmt.Errorf("failed to insert contractor: %w", err)
		}
	}

	return nil
}

func (s *storage) UpdateOrCreateMachines(machines []models.Machine) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	// Удаляем существующие записи
	_, err = tx.Exec("DELETE FROM machines")
	if err != nil {
		return fmt.Errorf("failed to delete machines: %w", err)
	}

	// Готовим SQL-запрос
	stmt, err := tx.Prepare("INSERT INTO machines (id, number, contractor_id) VALUES (?, ?, ?)")
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	// Приведение номера машины к нижнему регистру перед вставкой
	for _, machine := range machines {
		machine.Number = strings.ToLower(machine.Number) // Приведение к нижнему регистру
		_, err := stmt.Exec(machine.ID, machine.Number, machine.ContractorID)
		if err != nil {
			return fmt.Errorf("failed to insert machine: %w", err)
		}
	}

	return nil
}

// записывает с расчетом цены за куб
func (s *storage) UpdateOrCreatePriceLists(priceLists []models.PriceList) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	_, err = tx.Exec("DELETE FROM price_lists")
	if err != nil {
		return fmt.Errorf("failed to delete price lists: %w", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO price_lists (
			id, name, driver_price, dispatcher_price, driver_price_per_cube,
			dispatcher_price_per_cube, description, contractor_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, priceList := range priceLists {
		_, err := stmt.Exec(
			priceList.ID, priceList.Name, priceList.DriverPrice, priceList.DispatcherPrice,
			priceList.DriverPricePerCube/30, priceList.DispatcherPricePerCube/30,
			priceList.Description, priceList.ContractorID,
		)
		if err != nil {
			return fmt.Errorf("failed to insert price list: %w", err)
		}
	}

	return nil
}

// записывает с расчетом цены за куб
func (s *storage) UpdateOrCreateMainPriceLists(mainPriceLists []models.MainPriceList) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	_, err = tx.Exec("DELETE FROM main_price_list")
	if err != nil {
		return fmt.Errorf("failed to delete main price lists: %w", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO main_price_list (
			id, name, driver_price, dispatcher_price, driver_price_per_cube,
			dispatcher_price_per_cube, description, is_washing_required
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, mainPriceList := range mainPriceLists {
		_, err := stmt.Exec(
			mainPriceList.ID, mainPriceList.Name, mainPriceList.DriverPrice, mainPriceList.DispatcherPrice,
			mainPriceList.DriverPricePerCube/30, mainPriceList.DispatcherPricePerCube/30,
			mainPriceList.Description, mainPriceList.IsWashingRequired,
		)
		if err != nil {
			return fmt.Errorf("failed to insert main price list: %w", err)
		}
	}

	return nil
}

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

func (s *storage) GetAllContractors() ([]models.Contractor, error) {
	rows, err := s.db.Query("SELECT id, name FROM contractors")
	if err != nil {
		return nil, fmt.Errorf("failed to query contractors: %w", err)
	}
	defer rows.Close()

	var contractors []models.Contractor
	for rows.Next() {
		var c models.Contractor
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, fmt.Errorf("failed to scan contractor: %w", err)
		}
		contractors = append(contractors, c)
	}

	return contractors, nil
}

// расчитывает цены за куб, хуячит работника на 30 чтоб наверняка
func (s *storage) GetAllPriceLists() ([]models.PriceList, error) {
	rows, err := s.db.Query(`
		SELECT id, name, driver_price, dispatcher_price, 
		driver_price_per_cube, dispatcher_price_per_cube, 
		description, contractor_id 
		FROM price_lists
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query price lists: %w", err)
	}
	defer rows.Close()

	var priceLists []models.PriceList
	for rows.Next() {
		var p models.PriceList
		if err := rows.Scan(
			&p.ID, &p.Name, &p.DriverPrice, &p.DispatcherPrice,
			&p.DriverPricePerCube, &p.DispatcherPricePerCube,
			&p.Description, &p.ContractorID,
		); err != nil {
			return nil, fmt.Errorf("failed to scan price list: %w", err)
		}
		p.DispatcherPricePerCube = int(p.DispatcherPrice) / 30
		p.DriverPricePerCube = int(p.DriverPrice) / 30
		priceLists = append(priceLists, p)
	}

	return priceLists, nil
}

// расчитывает цены за куб, хуячит работника на 30 чтоб наверняка
func (s *storage) GetAllMainPriceLists() ([]models.MainPriceList, error) {
	rows, err := s.db.Query(`
		SELECT id, name, driver_price, dispatcher_price,
		description, is_washing_required 
		FROM main_price_list
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query main price lists: %w", err)
	}
	defer rows.Close()

	var mainPriceLists []models.MainPriceList
	for rows.Next() {
		var m models.MainPriceList
		if err := rows.Scan(
			&m.ID, &m.Name, &m.DriverPrice, &m.DispatcherPrice,
			&m.Description, &m.IsWashingRequired,
		); err != nil {
			return nil, fmt.Errorf("failed to scan main price list: %w", err)
		}
		m.DispatcherPricePerCube = int(m.DispatcherPrice) / 30
		m.DriverPricePerCube = int(m.DriverPrice) / 30
		mainPriceLists = append(mainPriceLists, m)
	}
	return mainPriceLists, nil
}
