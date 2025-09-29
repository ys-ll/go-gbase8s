package gbase8s

import "database/sql/driver"

type Result interface {
	driver.Result
	AllRowsAffected() []int64
	AllLastInsertIds() []int64
}

type result struct {
	affectedRow int64
	// insertIds   uint64
	insertId int64
}

func (res *result) LastInsertId() (int64, error) {
	// return res.insertIds[len(res.insertIds)-1], nil
	return res.insertId, nil
}

func (res *result) RowsAffected() (int64, error) {
	return res.affectedRow, nil
}
