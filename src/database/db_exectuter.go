package database

import (
	"context"

	"github.com/Mikel-217/smafo/global"
)

// Execute a sql statement
func (d *DbHandler) ExectuteSql(ctx context.Context, query string, args []any) (int64, error) {

	if query == "" {
		return 0, global.ERR_STRING_EMPTY
	}

	result, err := d.dbCon.ExecContext(ctx, query, args...)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}
