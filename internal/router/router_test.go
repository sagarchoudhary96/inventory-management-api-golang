package router_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	_ "inventory_management/docs"
	"inventory_management/internal/models"
	"inventory_management/internal/router"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestApp(t *testing.T) (*gin.Engine, sqlmock.Sqlmock) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	dialector := postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	})
	db, err := gorm.Open(dialector, &gorm.Config{})
	require.NoError(t, err)

	r := router.SetupRouter(db, nil)
	return r, mock
}

func TestHealthAndSwagger(t *testing.T) {
	r, _ := setupTestApp(t)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")

	wSwagger := httptest.NewRecorder()
	r.ServeHTTP(wSwagger, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	assert.Equal(t, http.StatusOK, wSwagger.Code)
	assert.Contains(t, wSwagger.Body.String(), "/inventory")
}

func TestGetAllItemsPaginationFilteringSorting(t *testing.T) {
	r, mock := setupTestApp(t)

	id1 := uuid.New().String()
	id2 := uuid.New().String()

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT count(*) FROM "items" WHERE LOWER(name) LIKE LOWER($1) ESCAPE '\' AND stock >= $2`,
	)).
		WithArgs("%lap%", 5).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	rows := sqlmock.NewRows([]string{"id", "name", "stock", "price"}).
		AddRow(id1, "Laptop Pro", 15, 1499.99).
		AddRow(id2, "Laptop Air", 10, 999.99)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM "items" WHERE LOWER(name) LIKE LOWER($1) ESCAPE '\' AND stock >= $2 ORDER BY price DESC, id ASC LIMIT $3 OFFSET $4`,
	)).
		WithArgs("%lap%", 5, 5, 5).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/inventory?name=lap&min_stock=5&sort=price&order=desc&limit=5&offset=5", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp models.InventoryListResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp.Data, 2)
	assert.Equal(t, int64(2), resp.Pagination.Total)
	assert.Equal(t, 5, resp.Pagination.Limit)
	assert.Equal(t, 5, resp.Pagination.Offset)
	assert.Equal(t, 2, resp.Pagination.Page)
	assert.Equal(t, 1, resp.Pagination.TotalPages)
	assert.Equal(t, "Laptop Pro", resp.Data[0].Name)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetAllItemsInvalidQueryParams(t *testing.T) {
	r, _ := setupTestApp(t)

	invalidURLs := []string{
		"/inventory?limit=0",
		"/inventory?limit=abc",
		"/inventory?offset=-1",
		"/inventory?page=0",
		"/inventory?min_stock=-2",
		"/inventory?min_stock=notanumber",
		"/inventory?sort=unknown",
		"/inventory?order=sideways",
	}

	for _, url := range invalidURLs {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		assert.Equal(t, http.StatusBadRequest, w.Code, "expected 400 for %s", url)
	}
}

func TestGetItemByID(t *testing.T) {
	r, mock := setupTestApp(t)
	itemID := uuid.New().String()

	// Invalid UUID -> 400
	wInvalid := httptest.NewRecorder()
	r.ServeHTTP(wInvalid, httptest.NewRequest(http.MethodGet, "/inventory/not-a-uuid", nil))
	assert.Equal(t, http.StatusBadRequest, wInvalid.Code)

	// Not found -> 404
	missingID := uuid.New().String()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "items" WHERE id = $1 ORDER BY "items"."id" LIMIT $2`)).
		WithArgs(missingID, 1).
		WillReturnError(gorm.ErrRecordNotFound)

	wNotFound := httptest.NewRecorder()
	r.ServeHTTP(wNotFound, httptest.NewRequest(http.MethodGet, "/inventory/"+missingID, nil))
	assert.Equal(t, http.StatusNotFound, wNotFound.Code)
	assert.Contains(t, wNotFound.Body.String(), "item not found")

	// Found -> 200
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "items" WHERE id = $1 ORDER BY "items"."id" LIMIT $2`)).
		WithArgs(itemID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "stock", "price"}).
			AddRow(itemID, "Laptop", 10, 999.99))

	wOK := httptest.NewRecorder()
	r.ServeHTTP(wOK, httptest.NewRequest(http.MethodGet, "/inventory/"+itemID, nil))
	require.Equal(t, http.StatusOK, wOK.Code)

	var item models.Item
	require.NoError(t, json.Unmarshal(wOK.Body.Bytes(), &item))
	assert.Equal(t, itemID, item.ID)
	assert.Equal(t, "Laptop", item.Name)
	assert.Equal(t, 10, item.Stock)
	assert.Equal(t, 999.99, item.Price)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateItem(t *testing.T) {
	r, mock := setupTestApp(t)

	// Valid item including stock=0 edge case
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "items"`).
		WithArgs(sqlmock.AnyArg(), "USB-C Hub", 0, 29.99).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	payload := `{"name":"USB-C Hub","stock":0,"price":29.99}`
	req := httptest.NewRequest(http.MethodPost, "/inventory", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)
	var created models.Item
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	_, err := uuid.Parse(created.ID)
	assert.NoError(t, err)
	assert.Equal(t, "USB-C Hub", created.Name)
	assert.Equal(t, 0, created.Stock)
	assert.Equal(t, 29.99, created.Price)
	require.NoError(t, mock.ExpectationsWereMet())

	// Invalid payloads -> 400
	invalidPayloads := []string{
		`{}`,
		`{"name":"   ","stock":5,"price":10.0}`,
		`{"name":"Item","stock":-1,"price":10.0}`,
		`{"name":"Item","stock":5,"price":-0.5}`,
		`{"name":"Item","stock":5}`,
		`{"name":"Item","price":10.0}`,
	}
	for _, body := range invalidPayloads {
		badReq := httptest.NewRequest(http.MethodPost, "/inventory", bytes.NewBufferString(body))
		badReq.Header.Set("Content-Type", "application/json")
		badW := httptest.NewRecorder()
		r.ServeHTTP(badW, badReq)
		assert.Equal(t, http.StatusBadRequest, badW.Code, "expected 400 for %s", body)
	}
}

func TestUpdateItem(t *testing.T) {
	r, mock := setupTestApp(t)
	itemID := uuid.New().String()

	// 404 when item does not exist
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "items" WHERE id = $1 ORDER BY "items"."id" LIMIT $2`)).
		WithArgs(itemID, 1).
		WillReturnError(gorm.ErrRecordNotFound)

	req404 := httptest.NewRequest(http.MethodPut, "/inventory/"+itemID, bytes.NewBufferString(`{"stock":12}`))
	req404.Header.Set("Content-Type", "application/json")
	w404 := httptest.NewRecorder()
	r.ServeHTTP(w404, req404)
	assert.Equal(t, http.StatusNotFound, w404.Code)

	// 200 on valid update
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "items" WHERE id = $1 ORDER BY "items"."id" LIMIT $2`)).
		WithArgs(itemID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "stock", "price"}).
			AddRow(itemID, "Laptop", 10, 999.99))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "items" SET "name"=$1,"stock"=$2,"price"=$3 WHERE "id" = $4`)).
		WithArgs("Laptop Pro", 15, 1199.99, itemID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	reqOK := httptest.NewRequest(http.MethodPut, "/inventory/"+itemID, bytes.NewBufferString(`{"name":"Laptop Pro","stock":15,"price":1199.99}`))
	reqOK.Header.Set("Content-Type", "application/json")
	wOK := httptest.NewRecorder()
	r.ServeHTTP(wOK, reqOK)
	require.Equal(t, http.StatusOK, wOK.Code)

	var updated models.Item
	require.NoError(t, json.Unmarshal(wOK.Body.Bytes(), &updated))
	assert.Equal(t, "Laptop Pro", updated.Name)
	assert.Equal(t, 15, updated.Stock)
	assert.Equal(t, 1199.99, updated.Price)

	// 400 on empty JSON update body
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "items" WHERE id = $1 ORDER BY "items"."id" LIMIT $2`)).
		WithArgs(itemID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "stock", "price"}).
			AddRow(itemID, "Laptop Pro", 15, 1199.99))

	reqEmpty := httptest.NewRequest(http.MethodPut, "/inventory/"+itemID, bytes.NewBufferString(`{}`))
	reqEmpty.Header.Set("Content-Type", "application/json")
	wEmpty := httptest.NewRecorder()
	r.ServeHTTP(wEmpty, reqEmpty)
	assert.Equal(t, http.StatusBadRequest, wEmpty.Code)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteItem(t *testing.T) {
	r, mock := setupTestApp(t)
	itemID := uuid.New().String()

	// Invalid UUID -> 400
	wInvalid := httptest.NewRecorder()
	r.ServeHTTP(wInvalid, httptest.NewRequest(http.MethodDelete, "/inventory/bad-id", nil))
	assert.Equal(t, http.StatusBadRequest, wInvalid.Code)

	// Not found -> 404
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "items" WHERE id = $1`)).
		WithArgs(itemID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	wNotFound := httptest.NewRecorder()
	r.ServeHTTP(wNotFound, httptest.NewRequest(http.MethodDelete, "/inventory/"+itemID, nil))
	assert.Equal(t, http.StatusNotFound, wNotFound.Code)

	// Deleted -> 200
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "items" WHERE id = $1`)).
		WithArgs(itemID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	wOK := httptest.NewRecorder()
	r.ServeHTTP(wOK, httptest.NewRequest(http.MethodDelete, "/inventory/"+itemID, nil))
	require.Equal(t, http.StatusOK, wOK.Code)
	assert.Contains(t, wOK.Body.String(), itemID)
	require.NoError(t, mock.ExpectationsWereMet())
}
