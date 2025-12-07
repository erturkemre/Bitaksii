package http

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"bitaksi/api-gateway/internal/infrastructure/http_client"

	"github.com/labstack/echo/v4"
)

type DriverProxyHandler struct {
	httpClient     *http_client.HTTPClient
	driverServiceURL string
}

func NewDriverProxyHandler(httpClient *http_client.HTTPClient, driverServiceURL string) *DriverProxyHandler {
	return &DriverProxyHandler{
		httpClient:      httpClient,
		driverServiceURL: driverServiceURL,
	}
}

// CreateDriver proxies POST /drivers to driver-service
func (h *DriverProxyHandler) CreateDriver(c echo.Context) error {
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	defer c.Request().Body.Close()

	req, err := http.NewRequest("POST", h.driverServiceURL+"/drivers", bytes.NewBuffer(body))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create request"})
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to reach driver service"})
	}
	defer resp.Body.Close()

	return h.proxyResponse(c, resp)
}

// UpdateDriver proxies PUT /drivers/:id to driver-service
func (h *DriverProxyHandler) UpdateDriver(c echo.Context) error {
	driverID := c.Param("id")
	
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	defer c.Request().Body.Close()

	req, err := http.NewRequest("PUT", h.driverServiceURL+"/drivers/"+driverID, bytes.NewBuffer(body))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create request"})
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to reach driver service"})
	}
	defer resp.Body.Close()

	return h.proxyResponse(c, resp)
}

// ListDrivers proxies GET /drivers to driver-service
func (h *DriverProxyHandler) ListDrivers(c echo.Context) error {
	queryString := c.Request().URL.RawQuery
	url := h.driverServiceURL + "/drivers"
	if queryString != "" {
		url = url + "?" + queryString
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create request"})
	}

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to reach driver service"})
	}
	defer resp.Body.Close()

	return h.proxyResponse(c, resp)
}

// NearbyDrivers proxies GET /drivers/nearby to driver-service
func (h *DriverProxyHandler) NearbyDrivers(c echo.Context) error {
	queryString := c.Request().URL.RawQuery
	url := h.driverServiceURL + "/drivers/nearby"
	if queryString != "" {
		url = url + "?" + queryString
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create request"})
	}

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to reach driver service"})
	}
	defer resp.Body.Close()

	return h.proxyResponse(c, resp)
}

func (h *DriverProxyHandler) proxyResponse(c echo.Context, resp *http.Response) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to read response"})
	}

	var result interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return c.String(resp.StatusCode, string(body))
	}

	return c.JSON(resp.StatusCode, result)
}
