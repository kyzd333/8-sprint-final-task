package main

import (
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrIncorrectParcelStatus = errors.New("incorrect parcel status")
	ErrRowScan               = errors.New("can't scan row from db")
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
		"INSERT INTO parcel (client, status, address, created_at) "+
			"VALUES (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("can't insert new parcel into db: %w", err)
	}

	insertedId, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("cant't get inserted parcel identificator(number): %w", err)
	}

	// верните идентификатор последней добавленной записи
	return int(insertedId), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	row := s.db.QueryRow(
		"SELECT number, client, status, address, created_at "+
			"FROM parcel WHERE number = :number",
		sql.Named("number", number),
	)

	// заполните объект Parcel данными из таблицы
	parcel := Parcel{}

	err := row.Scan(
		&parcel.Number, &parcel.Client, &parcel.Status,
		&parcel.Address, &parcel.CreatedAt)

	if err != nil {
		return Parcel{}, fmt.Errorf("%w: %w", ErrRowScan, err)
	}

	return parcel, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	rows, err := s.db.Query(
		"SELECT number, client, status, address, created_at "+
			"FROM parcel WHERE client = :client",
		sql.Named("client", client),
	)
	if err != nil {
		return nil, fmt.Errorf("can't get rows from db (GetByClient): %w", err)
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
			return nil, fmt.Errorf("%w: %w", ErrRowScan, err)
		}

		res = append(res, parcel)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%w (from \"for rows.Next()\" loop in GetByClient)", err)
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		return fmt.Errorf("can't update parcel status in db: %w", err)
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	_, err := s.db.Exec("UPDATE parcel SET address = :address "+
		"WHERE number = :number AND status = :status",
		sql.Named("address", address),
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered))
	if err != nil {
		return fmt.Errorf("can't update parcel address in db: %w", err)
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	_, err := s.db.Exec("DELETE FROM parcel "+
		"WHERE number = :number AND status = :status",
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered))
	if err != nil {
		return fmt.Errorf("can't delete parcel from db: %w", err)
	}
	return nil
}
