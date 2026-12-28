//go:build unit

package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestEnterpriseGroupAndRequestIdentity(t *testing.T) {
	id := int64(40)
	user := &service.User{ID: 1, Status: service.StatusActive, Enterprise: true, AllowedGroups: []int64{id}}
	group := &service.Group{ID: id, Status: service.StatusActive}
	key := &service.APIKey{ID: 11, UserID: 1, User: user, GroupID: &id, Group: group, BillingSource: service.APIKeyBillingBalance}
	require.True(t, validateAPIKeyGroupAllowed(key))
	ctx := service.WithGatewayGroupAccess(t.Context(), key)
	require.True(t, service.CanUseGatewayFallbackGroup(ctx, group))
	require.False(t, service.CanUseGatewayFallbackGroup(ctx, &service.Group{ID: id + 1, Status: service.StatusActive}))
	user.AllowedGroups = nil
	require.False(t, validateAPIKeyGroupAllowed(key))
	user.AllowedGroups = []int64{id}
	group.Platform = service.PlatformComposite
	require.False(t, validateAPIKeyGroupAllowed(key))
	group.Platform = service.PlatformOpenAI
	for _, source := range []string{service.APIKeyBillingSubscription, service.APIKeyBillingTeam} {
		key.BillingSource = source
		require.False(t, validateAPIKeyGroupAllowed(key))
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/", nil)
	c.Request.Header.Set("X-External-Order-ID", "order_123")
	tagged := enterpriseRequestKey(c, key)
	require.Equal(t, "order_123", tagged.EnterpriseRefs.Order)
	require.Empty(t, c.GetHeader("X-External-Order-ID"))
	require.Nil(t, key.EnterpriseRefs)
	c.Request.Header.Add("X-External-User-ID", "bad value")
	require.Nil(t, enterpriseRequestKey(c, key))
	require.Equal(t, 400, c.Writer.Status())
}

func BenchmarkEnterpriseGroupAccess(b *testing.B) {
	id := int64(8)
	key := &service.APIKey{GroupID: &id, User: &service.User{Enterprise: true, AllowedGroups: []int64{1, 2, 3, 4, 5, 6, 7, 8}}, Group: &service.Group{ID: id, Status: service.StatusActive}}
	b.ReportAllocs()
	for b.Loop() {
		if !validateAPIKeyGroupAllowed(key) {
			b.Fatal("access denied")
		}
	}
}
