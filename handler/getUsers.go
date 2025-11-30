package handler

import (
	"net/http"
	"ss-backend-challenge/infrastructure"
	"ss-backend-challenge/internal/cores/getUsers"

	"github.com/gin-gonic/gin"
)

type getUsersHdl struct {
	getUsers getUsers.Service
}

func NewGetUsersHdl(getUsers getUsers.Service) *getUsersHdl {
	return &getUsersHdl{getUsers: getUsers}
}

func (hdl getUsersHdl) HandlerFunc(c *gin.Context) {

	res, err := hdl.getUsers.Execute(c.Request.Context())
	if err != nil {
		c.Error(err)
		c.AbortWithStatusJSON(infrastructure.GetCodeError(err), gin.H{"status": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
