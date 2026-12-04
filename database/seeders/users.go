// database/seeders/users.go
package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
)

func users(ctx context.Context) error {
	password, err := hash.Make(ctx, "Abcd@1234")
	if err != nil {
		return err
	}

	_, err = db.Table("users").InsertOrIgnore(ctx,
		db.Values{
			"name":     "John Doe",
			"email":    "john@example.com",
			"password": password,
		},
		db.Values{
			"name":     "Jane Smith",
			"email":    "jane@example.com",
			"password": password,
		},
	)

	return err
}
