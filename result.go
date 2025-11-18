package gbase8s

type result struct {
	affectedRow int64
	insertId    int64
}

func (res *result) LastInsertId() (int64, error) {
	return res.insertId, nil
}

func (res *result) RowsAffected() (int64, error) {
	return res.affectedRow, nil
}
