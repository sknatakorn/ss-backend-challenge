package handler

import (
	"net/http"
	"ss-backend-challenge/infrastructure"
	"ss-backend-challenge/internal/cores/getUsersById"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
)

type getUserByIdHdl struct {
	getUsersById getUsersById.Service
}

func NewGetUsersByIdHdl(getUsersById getUsersById.Service) *getUserByIdHdl {
	return &getUserByIdHdl{getUsersById: getUsersById}
}

func (hdl getUserByIdHdl) HandlerFunc(c *gin.Context) {
	var request getUsersById.Request

	request.Id = c.Param("id")
	var validate = validator.New()
	if err := validate.Struct(request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := hdl.getUsersById.Execute(c.Request.Context(), request)
	if err != nil {
		c.Error(err)
		c.AbortWithStatusJSON(infrastructure.GetCodeError(err), gin.H{"status": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
