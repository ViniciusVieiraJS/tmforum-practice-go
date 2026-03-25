package main

import (
	"log"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"

	"tmforum-go/internal/api"
	"tmforum-go/internal/config"
	"tmforum-go/internal/database"
	"tmforum-go/internal/orchestration"
	"tmforum-go/internal/services/order"
)

// @title TM Forum Order API
// @version 1.0
// @description Order service API.
// @host localhost:8082
// @BasePath /tmf-api
func main() {
	cfg, err := config.Load("configs/order.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.Connect(cfg.Database.DSN)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	r := gin.Default()

	orderSvc := order.NewOrderService(db)
	customerGateway := orchestration.NewHTTPCustomerGateway(cfg.Services.CustomerBaseURL, http.DefaultClient)
	canvas := orchestration.NewCanvas(orderSvc, customerGateway)

	api.RegisterOrderRoutes(r, canvas)
	r.GET("/openapi.yaml", func(c *gin.Context) {
		c.File(filepath.Clean("docs/order_openapi.yaml"))
	})

	address := cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.Port)
	r.Run(address)
}
