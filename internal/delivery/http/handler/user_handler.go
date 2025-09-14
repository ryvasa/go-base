package handler

import (
	"base-project/internal/dto"
	"base-project/internal/usecase"
	"base-project/utils"
	"net/http"

	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

type UserHandlerInterface interface {
	GetUserById(c *gin.Context)
	GetAllUsers(c *gin.Context)
	UpdateUser(c *gin.Context)
	DeleteUser(c *gin.Context)
}

type UserHandlerImpl struct {
	userUc usecase.UserUseCaseInterface
}

func NewUserHandler(userUc usecase.UserUseCaseInterface) UserHandlerInterface {
	return &UserHandlerImpl{userUc}
}

func (h *UserHandlerImpl) GetUserById(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, utils.NewBadRequestError(err.Error()))
		return
	}
	user, err := h.userUc.GetUserByID(c, id)
	if err != nil {
		utils.ErrorResponse(c, err)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, user)
}

func (h *UserHandlerImpl) GetAllUsers(c *gin.Context) {
	pagination := &dto.PaginationDTO{
		Limit: 10,
		Page:  1,
		Sort:  "created_at desc",
	}
	if err := c.ShouldBindQuery(&pagination); err != nil {
		utils.ErrorResponse(c, err)
		return
	}

	if err := pagination.Validate(); err != nil {
		utils.ErrorResponse(c, utils.NewBadRequestError(err.Error()))
		return
	}

	users, err := h.userUc.GetAllUsers(c, pagination)
	if err != nil {
		utils.ErrorResponse(c, err)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, users)
}

func (h *UserHandlerImpl) UpdateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, utils.NewBadRequestError(err.Error()))
		return
	}
	var req dto.UserUpdateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewBadRequestError(err.Error()))
		return
	}
	updatedUser, err := h.userUc.UpdateUser(c, id, &req)
	if err != nil {
		utils.ErrorResponse(c, err)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, updatedUser)
}

func (h *UserHandlerImpl) DeleteUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, utils.NewBadRequestError(err.Error()))
		return
	}
	data, err := h.userUc.DeleteUser(c, id)
	if err != nil {
		utils.ErrorResponse(c, err)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, data)
}
