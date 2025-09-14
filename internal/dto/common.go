package dto

import (
	"errors"
	"time"
)

type (
	CommonResponse struct {
		Message string `json:"message"`
	}

	PaginationDTO struct {
		Limit  int            `json:"limit" form:"limit"`
		Page   int            `json:"page" form:"page"`
		Sort   string         `json:"sort" form:"sort"`
		Filter ParamFilterDTO `json:"filter" form:"filter"`
	}

	ParamFilterDTO struct {
		Name      string    `json:"name" form:"name"`
		StartDate time.Time `json:"start_date" form:"start_date"`
		EndDate   time.Time `json:"end_date" form:"end_date"`
	}
)

func (p *PaginationDTO) Validate() error {
	if p.Page < 1 {
		return errors.New("page must be greater than 0")
	}
	if p.Limit < 1 {
		return errors.New("limit must be greater than 0")
	}
	if p.Limit > 100 {
		return errors.New("limit must not exceed 100")
	}
	return nil
}
