package main

import (
	"log"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"

	"tmforum-go/internal/api"
	"tmforum-go/internal/config"
	"tmforum-go/internal/database"
	"tmforum-go/internal/services/customer"
)

// @title TM Forum Customer API
// @version 1.0
// @description Customer service API.
// @host localhost:8081
// @BasePath /tmf-api
func main() {
	cfg, err := config.Load("configs/customer.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.Connect(cfg.Database.DSN)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	r := gin.Default()

	custSvc := customer.NewCustomerService(db)
	api.RegisterCustomerRoutes(r, custSvc)
	r.GET("/openapi.yaml", func(c *gin.Context) {
		c.File(filepath.Clean("docs/customer_openapi.yaml"))
	})

	address := cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.Port)
	r.Run(address)
}
