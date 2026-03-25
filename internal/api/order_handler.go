package api

import (
	"net/http"
	"tmforum-go/internal/orchestration"
	"tmforum-go/internal/services/order"

	"github.com/gin-gonic/gin"
)

func RegisterOrderRoutes(r *gin.Engine, canvas *orchestration.Canvas) {
	tmf := r.Group("/tmf-api/productOrdering/v4")
	tmf.POST("/productOrder", createOrderHandler(canvas))
	tmf.GET("/productOrder/:id", getOrderHandler(canvas))
}

// createOrderHandler godoc
// @Summary Create an order
// @Description Creates an order after validating customer existence
// @Tags orders
// @Accept json
// @Produce json
// @Param order body order.Order true "Order payload"
// @Success 201 {object} order.Order
// @Failure 400 {object} ErrorResponse
// @Router /productOrdering/v4/productOrder [post]
func createOrderHandler(canvas *orchestration.Canvas) gin.HandlerFunc {
	return func(c *gin.Context) {
		var o order.Order
		if err := c.ShouldBindJSON(&o); err != nil {
			writeTMFError(c, http.StatusBadRequest, "invalidBody", err.Error())
			return
		}
		if o.ID == "" {
			writeTMFError(c, http.StatusBadRequest, "missingField", "id is required")
			return
		}
		if err := canvas.HandleNewOrder(o); err != nil {
			writeTMFError(c, http.StatusBadRequest, "businessError", err.Error())
			return
		}
		c.Header("Location", "/tmf-api/productOrdering/v4/productOrder/"+o.ID)
		c.JSON(http.StatusCreated, o)
	}
}

// getOrderHandler godoc
// @Summary Get product order by ID
// @Description Returns a product order by ID
// @Tags orders
// @Produce json
// @Param id path string true "Order ID"
// @Success 200 {object} order.Order
// @Failure 404 {object} ErrorResponse
// @Router /productOrdering/v4/productOrder/{id} [get]
func getOrderHandler(canvas *orchestration.Canvas) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		o, err := canvas.OrderService.GetOrder(id)
		if err != nil {
			writeTMFError(c, http.StatusNotFound, "notFound", err.Error())
			return
		}
		c.JSON(http.StatusOK, o)
	}
}
