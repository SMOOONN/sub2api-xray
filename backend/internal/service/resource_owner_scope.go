package service

import (
	"context"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

const (
	ResourceOwnerScopeSystem = "system"
	ResourceOwnerScopeUser   = "user"
)

// NormalizeResourceOwnerScope validates the optional admin resource ownership filter.
// An empty result means all resources.
func NormalizeResourceOwnerScope(raw string) (string, error) {
	scope := strings.ToLower(strings.TrimSpace(raw))
	switch scope {
	case "", "all":
		return "", nil
	case ResourceOwnerScopeSystem, ResourceOwnerScopeUser:
		return scope, nil
	default:
		return "", infraerrors.BadRequest("INVALID_RESOURCE_OWNER_SCOPE", "invalid resource owner scope")
	}
}

type redeemCodeOwnerScopeRepository interface {
	ListWithOwnerScope(ctx context.Context, params pagination.PaginationParams, codeType, status, search, ownerScope string) ([]RedeemCode, *pagination.PaginationResult, error)
}

func (s *adminServiceImpl) ListRedeemCodesByOwnerScope(ctx context.Context, page, pageSize int, codeType, status, search, ownerScope, sortBy, sortOrder string) ([]RedeemCode, int64, error) {
	repo, ok := s.redeemCodeRepo.(redeemCodeOwnerScopeRepository)
	if !ok {
		return nil, 0, infraerrors.ServiceUnavailable("RESOURCE_OWNER_FILTER_UNAVAILABLE", "resource owner filter is not available")
	}
	params := pagination.PaginationParams{Page: page, PageSize: pageSize, SortBy: sortBy, SortOrder: sortOrder}
	codes, result, err := repo.ListWithOwnerScope(ctx, params, codeType, status, search, ownerScope)
	if err != nil {
		return nil, 0, err
	}
	return codes, result.Total, nil
}
