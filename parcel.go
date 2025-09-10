package main

import (
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrIncorrectParcelStatus = errors.New("incorrect parcel status")
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	result, err := s.db.Exec(
		"insert into parcel (client, status, address, created_at) "+
			"values (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("ошибка при добавлении строки в таблицу parcel: %w", err)
	}

	insertedId, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ошибка при получении идентификатора добавленной записи: %w", err)
	}

	// верните идентификатор последней добавленной записи
	return int(insertedId), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	row := s.db.QueryRow(
		"select number, client, status, address, created_at "+
			"from parcel where number = :number",
		sql.Named("number", number),
	)

	// заполните объект Parcel данными из таблицы
	parcel := Parcel{}

	err := row.Scan(
		&parcel.Number, &parcel.Client, &parcel.Status,
		&parcel.Address, &parcel.CreatedAt)

	if err != nil {
		return parcel, fmt.Errorf(
			"ошибка при сканировании данных из строки таблицы: %w\n"+
				"number == %d", err, number,
		)
	}

	return parcel, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	rows, err := s.db.Query(
		"select number, client, status, address, created_at "+
			"from parcel where client = :client",
		sql.Named("client", client),
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении строк из бд: %w", err)
	}
	defer rows.Close()

	// заполните срез Parcel данными из таблицы
	var res []Parcel

	for rows.Next() {
		parcel := Parcel{}

		err = rows.Scan(
			&parcel.Number, &parcel.Client, &parcel.Status,
			&parcel.Address, &parcel.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании данных из строки таблицы: %w", err)
		}

		res = append(res, parcel)
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("update parcel set status = :status where number = :number",
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		return fmt.Errorf("ошибка при обновлении статуса посылки в бд: %w", err)
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	row := s.db.QueryRow("select status from parcel where number = :number",
		sql.Named("number", number))

	var status string
	err := row.Scan(&status)
	if err != nil {
		return fmt.Errorf("ошибка при сканировании данных из строки таблицы: %w", err)
	}

	if status == ParcelStatusRegistered {
		_, err := s.db.Exec("update parcel set address = :address where number = :number",
			sql.Named("address", address),
			sql.Named("number", number))
		if err != nil {
			return fmt.Errorf("ошибка при обновлении адреса посылки: %w", err)
		}
		return nil
	} else {
		return fmt.Errorf("ошибка при обновлении адреса посылки: %w", ErrIncorrectParcelStatus)
	}
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	row := s.db.QueryRow("select status from parcel where number = :number",
		sql.Named("number", number))

	var status string
	err := row.Scan(&status)
	if err != nil {
		return fmt.Errorf("ошибка при сканировании данных из строки таблицы: %w", err)
	}

	if status == ParcelStatusRegistered {
		_, err = s.db.Exec("delete from parcel where number = :number",
			sql.Named("number", number))
		if err != nil {
			return fmt.Errorf("ошибка при удалении строки из бд: %w", err)
		}
		return nil
	} else {
		// return fmt.Errorf("ошибка при удалении посылки: %w", ErrIncorrectParcelStatus)
		// fmt.Printf(
		// 	"посылка number = %d не удалена: "+
		// 		"для удаления у посылки должен быть статус registred\n", number)
		return nil
	}
}
