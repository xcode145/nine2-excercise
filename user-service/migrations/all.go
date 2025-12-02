package migrations

import "gofr.dev/pkg/gofr/migration"

func UsersTableAll() map[int64]migration.Migrate {
	return map[int64]migration.Migrate{
		202512010002: createTableUsers(),
	}
}
