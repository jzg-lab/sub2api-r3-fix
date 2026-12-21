//go:build unit

package handler

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestPersonalSpendRequiresSession(t *testing.T) {
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/usage/personal-spend?user_id=9", nil)
	(&UsageHandler{}).PersonalSpend(c)
	require.Equal(t, 401, rec.Code)
	require.Equal(t, "private, no-store", rec.Header().Get("Cache-Control"))
}

func TestPersonalSpendUsesAuthenticatedUserOnly(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("SELECT COALESCE").WithArgs(int64(7), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"cost"}).AddRow(2.78)).RowsWillBeClosed()
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	h := &UsageHandler{usageService: service.NewUsageService(nil, nil, client, nil)}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
	c.Request = httptest.NewRequest("GET", "/usage/personal-spend?user_id=9", nil)
	h.PersonalSpend(c)
	require.Equal(t, 200, rec.Code)
	require.Equal(t, "private, no-store", rec.Header().Get("Cache-Control"))
	var result struct {
		Data json.RawMessage `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
	require.JSONEq(t, `{"user_id":7,"today_actual_cost":2.78}`, string(result.Data))
	require.NoError(t, mock.ExpectationsWereMet())
}
