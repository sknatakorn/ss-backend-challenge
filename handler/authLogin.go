package handler

import (
	"net/http"
	"ss-backend-challenge/infrastructure"
	"ss-backend-challenge/internal/cores/authLogin"
	"ss-backend-challenge/middleware"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
)

type loginUserHdl struct {
	authLogin authLogin.Service
}

func NewLoginUserHdl(authLogin authLogin.Service) *loginUserHdl {
	return &loginUserHdl{authLogin: authLogin}
}

func (hdl loginUserHdl) HandlerFunc(c *gin.Context) {
	var request authLogin.Request
	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(err)
		c.AbortWithStatusJSON(infrastructure.GetCodeError(err), gin.H{"status": false, "message": err.Error()})

		return
	}
	var validate = validator.New()
	if err := validate.Struct(request); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	res, err := hdl.authLogin.Execute(c.Request.Context(), request)
	if err != nil {
		c.Error(err)
		c.AbortWithStatusJSON(infrastructure.GetCodeError(err), gin.H{"status": false, "message": err.Error()})
		return
	}
	token, _ := middleware.GenerateJWT(res.Id, res.Email)
	c.JSON(http.StatusOK, gin.H{"user": res, "token": token})
}
