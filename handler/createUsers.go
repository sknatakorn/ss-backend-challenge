package handler

import (
	"net/http"
	"ss-backend-challenge/infrastructure"
	"ss-backend-challenge/internal/cores/createUsers"
	"ss-backend-challenge/middleware"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
)

type createUserHdl struct {
	createUsers createUsers.Service
}

func NewCreateUserByIdHdl(createUsers createUsers.Service) *createUserHdl {
	return &createUserHdl{createUsers: createUsers}
}

func (hdl createUserHdl) HandlerFunc(c *gin.Context) {
	var request createUsers.Request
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

	res, err := hdl.createUsers.Execute(c.Request.Context(), request)
	if err != nil {
		c.Error(err)
		c.AbortWithStatusJSON(infrastructure.GetCodeError(err), gin.H{"status": false, "message": err.Error()})
		return
	}
	token, _ := middleware.GenerateJWT(res.Id, request.Email)
	c.JSON(http.StatusOK, gin.H{"user": request, "token": token})

}
