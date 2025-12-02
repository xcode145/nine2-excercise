package migrations

import "gofr.dev/pkg/gofr/migration"

const createListingTbl = `CREATE TABLE IF NOT EXISTS listings (
						id INT AUTO_INCREMENT PRIMARY KEY,
						user_id INT NOT NULL,
						price INT NOT NULL,
						listing_type VARCHAR(50) NOT NULL,
						created_at BIGINT NOT NULL,
						updated_at BIGINT NOT NULL
					);`

func createTableListings() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			_, err := d.SQL.Exec(createListingTbl)
			if err != nil {
				return err
			}
			return nil
		},
	}
}
