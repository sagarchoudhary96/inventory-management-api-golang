package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"inventory_management/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	defaultLimit = 10
	maxLimit     = 100
)

var allowedSortFields = map[string]string{
	"name":  "name",
	"stock": "stock",
	"price": "price",
}

var allowedSortOrders = map[string]string{
	"asc":  "ASC",
	"desc": "DESC",
}

// InventoryHandler handles HTTP requests for inventory CRUD operations.
type InventoryHandler struct {
	DB *gorm.DB
}

// NewInventoryHandler constructs an InventoryHandler with the provided GORM DB.
func NewInventoryHandler(db *gorm.DB) *InventoryHandler {
	return &InventoryHandler{DB: db}
}

// GetAllItems godoc
// @Summary      List inventory items
// @Description  Retrieve inventory items with pagination (limit/offset or page), sorting, and filtering.
// @Tags         inventory
// @Produce      json
// @Param        limit      query     int     false  "Maximum items to return (1-100, default 10)"
// @Param        offset     query     int     false  "Number of items to skip (default 0)"
// @Param        page       query     int     false  "Page number (1-based, ignored if offset is provided)"
// @Param        name       query     string  false  "Filter by item name (case-insensitive substring)"
// @Param        min_stock  query     int     false  "Filter items with stock >= min_stock"
// @Param        sort       query     string  false  "Sort field: name, stock, or price"
// @Param        sort_by    query     string  false  "Alias for sort: name, stock, or price"
// @Param        order      query     string  false  "Sort direction: asc or desc (default asc)"
// @Success      200        {object}  models.InventoryListResponse
// @Failure      400        {object}  models.ErrorResponse
// @Failure      429        {object}  models.ErrorResponse
// @Failure      500        {object}  models.ErrorResponse
// @Router       /inventory [get]
func (h *InventoryHandler) GetAllItems(c *gin.Context) {
	limit, offset, page, err := parsePaginationParams(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	orderClause, err := parseSortParams(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	query := h.DB.Model(&models.Item{})

	if nameFilter := strings.TrimSpace(c.Query("name")); nameFilter != "" {
		pattern := "%" + escapeLikePattern(nameFilter) + "%"
		query = query.Where(`LOWER(name) LIKE LOWER(?) ESCAPE '\'`, pattern)
	}

	if minStockStr := strings.TrimSpace(c.Query("min_stock")); minStockStr != "" {
		minStock, convErr := strconv.Atoi(minStockStr)
		if convErr != nil || minStock < 0 {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "min_stock must be a non-negative integer"})
			return
		}
		query = query.Where("stock >= ?", minStock)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to count inventory items"})
		return
	}

	items := make([]models.Item, 0)
	if err := query.Order(orderClause).Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to fetch inventory items"})
		return
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	c.JSON(http.StatusOK, models.InventoryListResponse{
		Data: items,
		Pagination: models.PaginationMeta{
			Total:      total,
			Limit:      limit,
			Offset:     offset,
			Page:       page,
			TotalPages: totalPages,
		},
	})
}

// GetItemByID godoc
// @Summary      Get a single inventory item
// @Description  Retrieve details for a single inventory item by its UUID.
// @Tags         inventory
// @Produce      json
// @Param        id   path      string  true  "Item UUID"
// @Success      200  {object}  models.Item
// @Failure      400  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      429  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /inventory/{id} [get]
func (h *InventoryHandler) GetItemByID(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid item ID format: must be a valid UUID"})
		return
	}

	var item models.Item
	if err := h.DB.First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to retrieve item"})
		return
	}

	c.JSON(http.StatusOK, item)
}

// CreateItem godoc
// @Summary      Create an inventory item
// @Description  Add a new item to the inventory with an auto-generated UUID.
// @Tags         inventory
// @Accept       json
// @Produce      json
// @Param        item  body      models.CreateItemRequest  true  "Item to create"
// @Success      201   {object}  models.Item
// @Failure      400   {object}  models.ErrorResponse
// @Failure      429   {object}  models.ErrorResponse
// @Failure      500   {object}  models.ErrorResponse
// @Router       /inventory [post]
func (h *InventoryHandler) CreateItem(c *gin.Context) {
	var req models.CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: fmt.Sprintf("invalid request payload: %v", err)})
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "name must not be empty"})
		return
	}

	item := models.Item{
		ID:    uuid.New().String(),
		Name:  name,
		Stock: *req.Stock,
		Price: *req.Price,
	}

	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to create item"})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// UpdateItem godoc
// @Summary      Update an inventory item
// @Description  Update an existing inventory item's name, stock, and/or price by UUID.
// @Tags         inventory
// @Accept       json
// @Produce      json
// @Param        id    path      string                    true  "Item UUID"
// @Param        item  body      models.UpdateItemRequest  true  "Fields to update"
// @Success      200   {object}  models.Item
// @Failure      400   {object}  models.ErrorResponse
// @Failure      404   {object}  models.ErrorResponse
// @Failure      429   {object}  models.ErrorResponse
// @Failure      500   {object}  models.ErrorResponse
// @Router       /inventory/{id} [put]
// @Router       /inventory/{id} [patch]
func (h *InventoryHandler) UpdateItem(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid item ID format: must be a valid UUID"})
		return
	}

	var item models.Item
	if err := h.DB.First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to retrieve item"})
		return
	}

	var req models.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: fmt.Sprintf("invalid request payload: %v", err)})
		return
	}

	if req.Name == nil && req.Stock == nil && req.Price == nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "at least one field (name, stock, price) must be provided"})
		return
	}

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "name must not be empty"})
			return
		}
		item.Name = trimmed
	}
	if req.Stock != nil {
		item.Stock = *req.Stock
	}
	if req.Price != nil {
		item.Price = *req.Price
	}

	if err := h.DB.Save(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to update item"})
		return
	}

	c.JSON(http.StatusOK, item)
}

// DeleteItem godoc
// @Summary      Delete an inventory item
// @Description  Delete an existing inventory item by its UUID.
// @Tags         inventory
// @Produce      json
// @Param        id   path      string  true  "Item UUID"
// @Success      200  {object}  models.DeleteResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      429  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /inventory/{id} [delete]
func (h *InventoryHandler) DeleteItem(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid item ID format: must be a valid UUID"})
		return
	}

	result := h.DB.Delete(&models.Item{}, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to delete item"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "item not found"})
		return
	}

	c.JSON(http.StatusOK, models.DeleteResponse{
		Message: "Item deleted successfully",
		ID:      id,
	})
}

func parsePaginationParams(c *gin.Context) (limit, offset, page int, err error) {
	limit = defaultLimit
	if limitStr := strings.TrimSpace(c.Query("limit")); limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil || limit < 1 {
			return 0, 0, 0, errors.New("limit must be a positive integer")
		}
		if limit > maxLimit {
			limit = maxLimit
		}
	}

	if offsetStr := strings.TrimSpace(c.Query("offset")); offsetStr != "" {
		offset, err = strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			return 0, 0, 0, errors.New("offset must be a non-negative integer")
		}
		page = (offset / limit) + 1
		return limit, offset, page, nil
	}

	page = 1
	if pageStr := strings.TrimSpace(c.Query("page")); pageStr != "" {
		page, err = strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			return 0, 0, 0, errors.New("page must be a positive integer")
		}
	}
	offset = (page - 1) * limit
	return limit, offset, page, nil
}

func parseSortParams(c *gin.Context) (string, error) {
	sortParam := strings.TrimSpace(c.Query("sort"))
	if sortParam == "" {
		sortParam = strings.TrimSpace(c.Query("sort_by"))
	}

	orderParam := strings.ToLower(strings.TrimSpace(c.Query("order")))
	if orderParam == "" {
		orderParam = "asc"
	}

	sqlOrder, ok := allowedSortOrders[orderParam]
	if !ok {
		return "", errors.New("order must be 'asc' or 'desc'")
	}

	if sortParam == "" {
		return "id ASC", nil
	}

	col, ok := allowedSortFields[strings.ToLower(sortParam)]
	if !ok {
		return "", errors.New("sort field must be one of: name, stock, price")
	}

	return fmt.Sprintf("%s %s, id ASC", col, sqlOrder), nil
}

func escapeLikePattern(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(s)
}
