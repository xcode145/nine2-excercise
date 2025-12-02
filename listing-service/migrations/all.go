package migrations

import "gofr.dev/pkg/gofr/migration"

func ListingsTableAll() map[int64]migration.Migrate {
	return map[int64]migration.Migrate{
		202512010001: createTableListings(),
	}
}
