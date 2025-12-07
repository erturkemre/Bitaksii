package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"bitaksi/driver-service/internal/application"
	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"
)

type DriverHandler struct {
	createUseCase     *application.CreateDriverUseCase
	updateUseCase     *application.UpdateDriverUseCase
	listUseCase       *application.ListDriversUseCase
	nearbyUseCase     *application.NearbyDriversUseCase
}

func NewDriverHandler(
	createUseCase *application.CreateDriverUseCase,
	updateUseCase *application.UpdateDriverUseCase,
	listUseCase *application.ListDriversUseCase,
	nearbyUseCase *application.NearbyDriversUseCase,
) *DriverHandler {
	return &DriverHandler{
		createUseCase:     createUseCase,
		updateUseCase:     updateUseCase,
		listUseCase:       listUseCase,
		nearbyUseCase:     nearbyUseCase,
	}
}

// CreateDriver handles POST /drivers
func (h *DriverHandler) CreateDriver(c echo.Context) error {
	var req dto.CreateDriverRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	resp, err := h.createUseCase.Execute(c.Request().Context(), &req)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(http.StatusCreated, resp)
}

// UpdateDriver handles PUT /drivers/:id
func (h *DriverHandler) UpdateDriver(c echo.Context) error {
	driverID := c.Param("id")

	var req dto.UpdateDriverRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	resp, err := h.updateUseCase.Execute(c.Request().Context(), driverID, &req)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(http.StatusOK, resp)
}

// ListDrivers handles GET /drivers
func (h *DriverHandler) ListDrivers(c echo.Context) error {
	pageStr := c.QueryParam("page")
	pageSizeStr := c.QueryParam("pageSize")
	
	page := int64(1)
	pageSize := int64(20)
	
	if pageStr != "" {
		if p, err := strconv.ParseInt(pageStr, 10, 64); err == nil {
			page = p
		}
	}
	if pageSizeStr != "" {
		if ps, err := strconv.ParseInt(pageSizeStr, 10, 64); err == nil {
			pageSize = ps
		}
	}

	params := &dto.PaginationParams{
		Page:     page,
		PageSize: pageSize,
	}

	resp, err := h.listUseCase.Execute(c.Request().Context(), params)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(http.StatusOK, resp)
}

// NearbyDrivers handles GET /drivers/nearby
func (h *DriverHandler) NearbyDrivers(c echo.Context) error {
	latStr := c.QueryParam("lat")
	lonStr := c.QueryParam("lon")
	taxiType := c.QueryParam("taxiType")
	radiusStr := c.QueryParam("radius")

	if latStr == "" || lonStr == "" || taxiType == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "missing required parameters: lat, lon, taxiType"})
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid latitude"})
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid longitude"})
	}

	radius := 6.0
	if radiusStr != "" {
		if r, err := strconv.ParseFloat(radiusStr, 64); err == nil {
			radius = r
		}
	}

	req := &dto.NearbyDriversRequest{
		Lat:      lat,
		Lon:      lon,
		TaxiType: taxiType,
		Radius:   radius,
	}

	resp, err := h.nearbyUseCase.Execute(c.Request().Context(), req)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *DriverHandler) handleError(c echo.Context, err error) error {
	switch err {
	case domain.ErrDriverNotFound:
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case domain.ErrInvalidDriverData, domain.ErrInvalidCoordinates, domain.ErrInvalidRadius:
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case domain.ErrDuplicatePlate:
		return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}
