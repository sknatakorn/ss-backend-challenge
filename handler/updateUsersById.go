package handler

import (
	"ss-backend-challenge/infrastructure"
	"ss-backend-challenge/internal/cores/updateUsersById"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
)

type updateUserByIdHdl struct {
	updateUsersById updateUsersById.Service
}

func NewUpdateUsersByIdHdl(updateUsersById updateUsersById.Service) *updateUserByIdHdl {
	return &updateUserByIdHdl{updateUsersById: updateUsersById}
}

func (hdl updateUserByIdHdl) HandlerFunc(c *gin.Context) {
	var request updateUsersById.Request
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
	err := hdl.updateUsersById.Execute(c.Request.Context(), request)
	if err != nil {
		c.Error(err)
		c.AbortWithStatusJSON(infrastructure.GetCodeError(err), gin.H{"status": false, "message": err.Error()})
		return
	}
	c.JSON(200, "Update Success!")
}
