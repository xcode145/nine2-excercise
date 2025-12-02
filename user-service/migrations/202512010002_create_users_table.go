package migrations

import "gofr.dev/pkg/gofr/migration"

const createUsersTbl = `CREATE TABLE IF NOT EXISTS users (
						id INT AUTO_INCREMENT PRIMARY KEY,
						name VARCHAR(255) NOT NULL,
						created_at BIGINT NOT NULL,
						updated_at BIGINT NOT NULL
					);`

func createTableUsers() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			_, err := d.SQL.Exec(createUsersTbl)
			if err != nil {
				return err
			}
			return nil
		},
	}
}
