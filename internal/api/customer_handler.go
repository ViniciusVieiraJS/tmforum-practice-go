package api

import (
	"net/http"
	"tmforum-go/internal/services/customer"

	"github.com/gin-gonic/gin"
)

func RegisterCustomerRoutes(r *gin.Engine, svc customer.CustomerService) {
	tmf := r.Group("/tmf-api/customerManagement/v4")
	tmf.GET("/customer/:id", getCustomerHandler(svc))
	tmf.POST("/customer", createCustomerHandler(svc))
}

// getCustomerHandler godoc
// @Summary Get customer by ID
// @Description Returns a customer by ID
// @Tags customers
// @Produce json
// @Param id path string true "Customer ID"
// @Success 200 {object} customer.Customer
// @Failure 404 {object} ErrorResponse
// @Router /customerManagement/v4/customer/{id} [get]
func getCustomerHandler(svc customer.CustomerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		cust, err := svc.GetCustomer(id)
		if err != nil {
			writeTMFError(c, http.StatusNotFound, "notFound", err.Error())
			return
		}
		c.JSON(http.StatusOK, cust)
	}
}

// createCustomerHandler godoc
// @Summary Create a customer
// @Description Creates a new customer
// @Tags customers
// @Accept json
// @Produce json
// @Param customer body customer.Customer true "Customer payload"
// @Success 201 {object} customer.Customer
// @Failure 400 {object} ErrorResponse
// @Router /customerManagement/v4/customer [post]
func createCustomerHandler(svc customer.CustomerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var cust customer.Customer
		if err := c.ShouldBindJSON(&cust); err != nil {
			writeTMFError(c, http.StatusBadRequest, "invalidBody", err.Error())
			return
		}
		if cust.ID == "" {
			writeTMFError(c, http.StatusBadRequest, "missingField", "id is required")
			return
		}
		created, _ := svc.CreateCustomer(cust)
		c.Header("Location", "/tmf-api/customerManagement/v4/customer/"+created.ID)
		c.JSON(http.StatusCreated, created)
	}
}
