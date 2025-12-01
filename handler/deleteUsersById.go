package handler

import (
	"net/http"
	"ss-backend-challenge/infrastructure"
	"ss-backend-challenge/internal/cores/deleteUsersById"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
)

type deleteUserByIdHdl struct {
	deleteUsersById deleteUsersById.Service
}

func NewDeleteUsersByIdHdl(deleteUsersById deleteUsersById.Service) *deleteUserByIdHdl {
	return &deleteUserByIdHdl{deleteUsersById: deleteUsersById}
}

func (hdl deleteUserByIdHdl) HandlerFunc(c *gin.Context) {
	var request deleteUsersById.Request

	request.Id = c.Param("id")
	var validate = validator.New()
	if err := validate.Struct(request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := hdl.deleteUsersById.Execute(c.Request.Context(), request)
	if err != nil {
		c.AbortWithStatusJSON(infrastructure.GetCodeError(err), gin.H{"status": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, "Delete Success")
}
