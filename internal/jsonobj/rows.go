package jsonobj

import "database/sql"

// FromRows reads every row as an object with the table's column order, as
// `SELECT *` rows reached clients from the Node server.
func FromRows(rows *sql.Rows) ([]*Object, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []*Object{}
	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		o := New()
		for i, c := range cols {
			if b, ok := values[i].([]byte); ok {
				values[i] = string(b)
			}
			o.Set(c, values[i])
		}
		out = append(out, o)
	}
	return out, rows.Err()
}
