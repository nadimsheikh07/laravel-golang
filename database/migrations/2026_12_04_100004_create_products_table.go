package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("category_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("description").Nullable()
		table.BigInteger("price_cents")
		table.Timestamps()
		table.Index("category_id", "id")
	})
}
