package sqlite

import (
	"database/sql"
)

type DB struct {
	*sql.DB
}
