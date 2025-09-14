package database

import (
	"base-project/internal/dto"

	"gorm.io/gorm"
)

func GetPaginationScope(pagination *dto.PaginationDTO) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		page := pagination.Page
		if page == 0 {
			page = 1
		}
		limit := pagination.Limit
		if limit == 0 {
			limit = 10
		}
		sort := pagination.Sort
		if sort == "" {
			sort = "created_at desc"
		}
		offset := (page - 1) * limit
		return db.
			Offset(offset).
			Limit(limit).
			Order(sort)
	}
}

func ApplyFilters(filter *dto.ParamFilterDTO) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if filter.Name != "" {
			db = db.Where("first_name LIKE ?", "%"+filter.Name+"%").Or("last_name LIKE ?", "%"+filter.Name+"%")
		}
		if !filter.StartDate.IsZero() {
			db = db.Where("created_at >= ?", filter.StartDate)
		}
		if !filter.EndDate.IsZero() {
			db = db.Where("created_at <= ?", filter.EndDate)
		}
		return db
	}
}
