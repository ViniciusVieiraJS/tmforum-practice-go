package orchestration

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type CustomerGateway interface {
	EnsureCustomerExists(id string) error
}

type HTTPCustomerGateway struct {
	baseURL    string
	httpClient *http.Client
}

func NewHTTPCustomerGateway(baseURL string, httpClient *http.Client) *HTTPCustomerGateway {
	trimmedBaseURL := strings.TrimRight(baseURL, "/")
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &HTTPCustomerGateway{
		baseURL:    trimmedBaseURL,
		httpClient: httpClient,
	}
}

func (g *HTTPCustomerGateway) EnsureCustomerExists(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("customer_id is required")
	}

	endpoint := g.baseURL + "/tmf-api/customerManagement/v4/customer/" + url.PathEscape(id)
	resp, err := g.httpClient.Get(endpoint)
	if err != nil {
		return fmt.Errorf("customer contract call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return nil
	}
	if resp.StatusCode == http.StatusNotFound {
		return errors.New("customer not found")
	}

	return fmt.Errorf("customer contract returned status %d", resp.StatusCode)
}
