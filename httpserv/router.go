package httpserv

import (
	"ss-backend-challenge/handler"
	"ss-backend-challenge/internal/cores/authLogin"
	"ss-backend-challenge/internal/cores/createUsers"
	"ss-backend-challenge/internal/cores/deleteUsersById"
	"ss-backend-challenge/internal/cores/getUsers"
	"ss-backend-challenge/internal/cores/getUsersById"
	"ss-backend-challenge/internal/cores/updateUsersById"
	"ss-backend-challenge/internal/ports/authLoginDb"
	"ss-backend-challenge/internal/ports/createUsersDb"
	"ss-backend-challenge/internal/ports/deleteUsersByIdDb"
	"ss-backend-challenge/internal/ports/getUsersByIdDb"
	"ss-backend-challenge/internal/ports/getUsersDb"
	"ss-backend-challenge/internal/ports/updateUsersByIdDb"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func bindCreateUsersByIdRoute(r *gin.RouterGroup, collection *mongo.Collection) {
	db := createUsersDb.NewAdapterDb(collection)
	service := createUsers.NewService(db)
	hdl := handler.NewCreateUserByIdHdl(service)

	r.POST("/users", hdl.HandlerFunc)
}

func bindGetUsersByIdRoute(r *gin.RouterGroup, collection *mongo.Collection) {
	db := getUsersByIdDb.NewAdapterDb(collection)
	service := getUsersById.NewService(db)
	hdl := handler.NewGetUsersByIdHdl(service)

	r.GET("/users/:id", hdl.HandlerFunc)
}
func bindGetUsersRoute(r *gin.RouterGroup, collection *mongo.Collection) {
	db := getUsersDb.NewAdapterDb(collection)
	service := getUsers.NewService(db)
	hdl := handler.NewGetUsersHdl(service)

	r.GET("/users", hdl.HandlerFunc)
}
func bindUpdateUsersByIdRoute(r *gin.RouterGroup, collection *mongo.Collection) {
	db := updateUsersByIdDb.NewAdapterDb(collection)
	service := updateUsersById.NewService(db)
	hdl := handler.NewUpdateUsersByIdHdl(service)

	r.PUT("/users", hdl.HandlerFunc)
}

func bindDeleteUsersByIdRoute(r *gin.RouterGroup, collection *mongo.Collection) {
	db := deleteUsersByIdDb.NewAdapterDb(collection)
	service := deleteUsersById.NewService(db)
	hdl := handler.NewDeleteUsersByIdHdl(service)

	r.DELETE("/users/:id", hdl.HandlerFunc)
}

func bindAuthLoginRoute(r *gin.RouterGroup, collection *mongo.Collection) {
	db := authLoginDb.NewAdapterDb(collection)
	service := authLogin.NewService(db)
	hdl := handler.NewLoginUserHdl(service)

	r.POST("/auth/login", hdl.HandlerFunc)
}
