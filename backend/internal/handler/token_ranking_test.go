//go:build unit

package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestTokenRankingRejectsAnonymousAndInvalidPeriod(t *testing.T) {
	for _, authenticated := range []bool{false, true} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest("GET", "/?period=all&user_id=99", nil)
		expected := 401
		if authenticated {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1})
			expected = 400
		}
		(&UsageHandler{}).TokenRanking(c)
		require.Equal(t, expected, rec.Code)
	}
}
