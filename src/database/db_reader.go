package database

import (
	"context"
	"reflect"

	globalerrors "github.com/Mikel-217/smafo/global/errors"
)

func (d *DbHandler) QueryOne[T any](ctx context.Context, query string, args []any) (T, error) {

	var tmp T

	if query == "" {
		return tmp, globalerrors.ERR_STRING_EMPTY
	}

	results, err := d.QueryMany[T](ctx, query, args)

	if err != nil {
		return tmp, err
	}

	if len(results) != 1 {
		return tmp, globalerrors.ERR_TOO_MUCH
	}

	return results[0], nil
}

func (d *DbHandler) QueryMany[T any](ctx context.Context, query string, args []any) ([]T, error) {

	if query == "" {
		return nil, globalerrors.ERR_STRING_EMPTY
	}

	rows, err := d.dbCon.QueryContext(ctx, query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	// Check if the rows have an error
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	columns, err := rows.Columns()

	if err != nil {
		return nil, err
	}

	items := make([]T, 0, 100)

	for rows.Next() {

		var item T

		v := reflect.ValueOf(&item).Elem()

		fieldPointers := make([]any, len(columns))

		for i := range columns {
			fieldPointers[i] = v.Field(i).Addr().Pointer()
		}

		if err := rows.Scan(fieldPointers...); err != nil {
			return items, err
		}

		items = append(items, item)
	}

	return items, nil
}
