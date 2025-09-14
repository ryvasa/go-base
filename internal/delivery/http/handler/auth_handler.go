package handler

import (
	"base-project/internal/dto"
	"base-project/internal/usecase"
	"base-project/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandlerInterface interface {
	SignIn(c *gin.Context)
	SignUp(c *gin.Context)
	SignOut(c *gin.Context)
	GetCurrentUser(c *gin.Context)
}

type AuthHandlerImpl struct {
	userUc   usecase.AuthUseCaseInterface
	authUtil utils.AuthUtil
}

func NewAuthHandler(userUc usecase.AuthUseCaseInterface, authUtil utils.AuthUtil) AuthHandlerInterface {
	return &AuthHandlerImpl{userUc, authUtil}
}

func (h *AuthHandlerImpl) SignIn(c *gin.Context) {
	var req dto.SignInDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewBadRequestError(err.Error()))
		return
	}
	createdAuth, err := h.userUc.SignIn(c, &req)
	if err != nil {
		utils.ErrorResponse(c, err)
		return
	}
	c.SetCookie("access_token", createdAuth.Token, 3600, "/", "localhost", true, true)
	utils.SuccessResponse(c, http.StatusOK, createdAuth.User)
}

func (h *AuthHandlerImpl) SignUp(c *gin.Context) {
	var req dto.SignUpDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewBadRequestError(err.Error()))
		return
	}
	createdAuth, err := h.userUc.SignUp(c, &req)
	if err != nil {
		utils.ErrorResponse(c, err)
		return
	}
	c.SetCookie("access_token", createdAuth.Token, 3600, "/", "localhost", true, true)
	utils.SuccessResponse(c, http.StatusCreated, createdAuth.User)
}

func (h *AuthHandlerImpl) GetCurrentUser(c *gin.Context) {
	id, err := h.authUtil.GetAuthUserID(c)
	if err != nil {
		utils.ErrorResponse(c, err)
		return
	}
	user, err := h.userUc.GetCurrentUser(c, id)
	if err != nil {
		utils.ErrorResponse(c, err)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, user)
}

func (h *AuthHandlerImpl) SignOut(c *gin.Context) {
	c.SetCookie("access_token", "", -1, "/", "localhost", true, true)
	utils.SuccessResponse(c, http.StatusOK, nil)
}
