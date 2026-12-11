package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRedeemListAndExportOwnerScopeFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	adminSvc := newStubAdminService()
	h := NewRedeemHandler(adminSvc, nil)
	router.GET("/api/v1/admin/redeem-codes", h.List)
	router.GET("/api/v1/admin/redeem-codes/export", h.Export)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/redeem-codes?owner_scope=user&status=unused", nil)
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "user", adminSvc.lastListRedeemCodes.ownerScope)
	require.Equal(t, "unused", adminSvc.lastListRedeemCodes.status)

	recExport := httptest.NewRecorder()
	reqExport := httptest.NewRequest(http.MethodGet, "/api/v1/admin/redeem-codes/export?owner_scope=system", nil)
	router.ServeHTTP(recExport, reqExport)
	require.Equal(t, http.StatusOK, recExport.Code)
	require.Equal(t, "system", adminSvc.lastListRedeemCodes.ownerScope)

	recBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/admin/redeem-codes?owner_scope=invalid", nil)
	router.ServeHTTP(recBad, reqBad)
	require.Equal(t, http.StatusBadRequest, recBad.Code)
}
