package service

import (
	"context"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"

	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
)

type stubMenuServiceClient struct {
	permissionV1.MenuServiceClient
	items []*permissionV1.Menu
	err   error
}

func (c *stubMenuServiceClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &permissionV1.ListMenuResponse{Items: c.items}, nil
}

func TestExpandMenuAncestorIDs(t *testing.T) {
	svc := &AdminPortalService{
		menuServiceClient: &stubMenuServiceClient{
			items: []*permissionV1.Menu{
				{
					Id: trans.Ptr(int64(1)),
					Children: []*permissionV1.Menu{
						{
							Id:       trans.Ptr(int64(2)),
							ParentId: trans.Ptr(int64(1)),
							Children: []*permissionV1.Menu{
								{Id: trans.Ptr(int64(3)), ParentId: trans.Ptr(int64(2))},
							},
						},
					},
				},
				{Id: trans.Ptr(int64(10)), ParentId: trans.Ptr(int64(11))},
				{Id: trans.Ptr(int64(11)), ParentId: trans.Ptr(int64(10))}, // cycle guard
			},
		},
	}

	got, err := svc.expandMenuAncestorIDs(context.Background(), []int64{3})
	require.NoError(t, err)
	sort.Slice(got, func(i, j int) bool { return got[i] < got[j] })
	assert.Equal(t, []int64{1, 2, 3}, got)

	// Cycle does not loop infinitely
	gotCycle, err := svc.expandMenuAncestorIDs(context.Background(), []int64{10})
	require.NoError(t, err)
	sort.Slice(gotCycle, func(i, j int) bool { return gotCycle[i] < gotCycle[j] })
	assert.Equal(t, []int64{10, 11}, gotCycle)

	// Empty input returns empty without error
	gotEmpty, err := svc.expandMenuAncestorIDs(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, gotEmpty)
}
