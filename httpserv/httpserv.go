package httpserv

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"ss-backend-challenge/infrastructure"
	"ss-backend-challenge/middleware"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	r := gin.Default()
	r.Use(middleware.GinLogging())
	dbName := viper.GetString("mongo.test-db.name")
	collectionName := viper.GetString("mongo.test-db.user-collection")
	userCollection := infrastructure.GetCollection(dbName, collectionName)
	_, _ = userCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})

	public := r.Group("")
	{
		bindCreateUsersByIdRoute(public, userCollection)
		bindAuthLoginRoute(public, userCollection)
	}
	auth := r.Group("")
	auth.Use(middleware.GinJWTMiddleware())
	{
		bindGetUsersByIdRoute(auth, userCollection)
		bindGetUsersRoute(auth, userCollection)
		bindUpdateUsersByIdRoute(auth, userCollection)
		bindDeleteUsersByIdRoute(auth, userCollection)
	}

	go userCountWorker(ctx, userCollection)
	appPort := viper.GetString("app.port")
	if appPort == "" {
		appPort = "8080"
	}
	srv := &http.Server{
		Addr:    ":" + appPort,
		Handler: r,
	}

	go func() {
		log.Println("Server running on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	gracefulShutdown(srv, cancel, 10*time.Second)

}

func gracefulShutdown(srv *http.Server, cancelFunc context.CancelFunc, timeout time.Duration) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// cancel background workers
	cancelFunc()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited gracefully")
}

func userCountWorker(ctx context.Context, userCollection *mongo.Collection) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			cnt, _ := infrastructure.Count(context.Background(), userCollection)
			log.Println("user count:", cnt)
		case <-ctx.Done():
			log.Println("userCountWorker stopped")
			return
		}
	}
}
