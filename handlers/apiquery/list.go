package apiquery

import (
	"slices"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"
)

type Filters struct {
	Search    string `json:"search"`
	Sort      string `json:"sort"`
	Direction string `json:"direction"`
	PerPage   int    `json:"per_page"`
}

func Read(r *web.Request) (Filters, error) {
	filters, err := r.Query[Filters]()
	if err != nil {
		return Filters{}, err
	}
	if filters.PerPage < 1 {
		filters.PerPage = 20
	}
	if filters.PerPage > 100 {
		filters.PerPage = 100
	}
	filters.Search = strings.TrimSpace(filters.Search)
	filters.Direction = strings.ToLower(filters.Direction)
	if filters.Direction != "desc" {
		filters.Direction = "asc"
	}

	return filters, nil
}

func Apply[T any](query *model.Builder[T], filters Filters, searchColumns, sortColumns []string) *model.Builder[T] {
	if filters.Search != "" && len(searchColumns) > 0 {
		pattern := "%" + filters.Search + "%"
		query = query.WhereGroup(func(group *model.Builder[T]) *model.Builder[T] {
			for index, column := range searchColumns {
				if index == 0 {
					group = group.WhereLike(column, pattern, false)
				} else {
					group = group.OrWhereLike(column, pattern, false)
				}
			}
			return group
		})
	}

	column := filters.Sort
	if !slices.Contains(sortColumns, column) {
		column = "id"
	}
	if filters.Direction == "desc" {
		query = query.OrderByDesc(column)
		if column != "id" {
			query = query.OrderByDesc("id")
		}
	} else {
		query = query.OrderBy(column)
		if column != "id" {
			query = query.OrderBy("id")
		}
	}

	return query
}
