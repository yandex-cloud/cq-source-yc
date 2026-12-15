package yc

import (
	"bytes"
	"context"
	"net"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yandex-cloud/go-genproto/yandex/cloud/endpoint"
	"github.com/yandex-cloud/go-genproto/yandex/cloud/organizationmanager/v1"
	"github.com/yandex-cloud/go-genproto/yandex/cloud/resourcemanager/v1"
	ycsdk "github.com/yandex-cloud/go-sdk"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fakeCloud is an installation of the given organizations, clouds and folders.
// The fake* servers below serve discovery and the List methods the hierarchy
// is built with; each is a type of its own, as the Unimplemented servers they
// embed share method names.
type fakeCloud struct {
	addr          string
	organizations []string
	clouds        map[string][]string // by organization
	folders       map[string][]string // by cloud
}

type fakeEndpoints struct {
	endpoint.UnimplementedApiEndpointServiceServer
	*fakeCloud
}

func (f fakeEndpoints) List(_ context.Context, _ *endpoint.ListApiEndpointsRequest) (*endpoint.ListApiEndpointsResponse, error) {
	return &endpoint.ListApiEndpointsResponse{Endpoints: []*endpoint.ApiEndpoint{
		{Id: string(ycsdk.OrganizationManagementServiceID), Address: f.addr},
		{Id: string(ycsdk.ResourceManagementServiceID), Address: f.addr},
	}}, nil
}

type fakeOrganizations struct {
	organizationmanager.UnimplementedOrganizationServiceServer
	*fakeCloud
}

func (f fakeOrganizations) List(_ context.Context, _ *organizationmanager.ListOrganizationsRequest) (*organizationmanager.ListOrganizationsResponse, error) {
	resp := &organizationmanager.ListOrganizationsResponse{}
	for _, id := range f.organizations {
		resp.Organizations = append(resp.Organizations, &organizationmanager.Organization{Id: id})
	}
	return resp, nil
}

type fakeClouds struct {
	resourcemanager.UnimplementedCloudServiceServer
	*fakeCloud
}

func (f fakeClouds) List(_ context.Context, req *resourcemanager.ListCloudsRequest) (*resourcemanager.ListCloudsResponse, error) {
	clouds, ok := f.clouds[req.GetOrganizationId()]
	if !ok {
		// what resource-manager answers for an organization that is gone
		return nil, status.Errorf(codes.FailedPrecondition, "Organization '%s' was not found", req.GetOrganizationId())
	}
	resp := &resourcemanager.ListCloudsResponse{}
	for _, id := range clouds {
		resp.Clouds = append(resp.Clouds, &resourcemanager.Cloud{Id: id, OrganizationId: req.GetOrganizationId()})
	}
	return resp, nil
}

type fakeFolders struct {
	resourcemanager.UnimplementedFolderServiceServer
	*fakeCloud
}

func (f fakeFolders) List(_ context.Context, req *resourcemanager.ListFoldersRequest) (*resourcemanager.ListFoldersResponse, error) {
	resp := &resourcemanager.ListFoldersResponse{}
	for _, id := range f.folders[req.GetCloudId()] {
		resp.Folders = append(resp.Folders, &resourcemanager.Folder{Id: id, CloudId: req.GetCloudId()})
	}
	return resp, nil
}

// startFakeCloud serves f on a local port and returns an SDK connected to it,
// with the endpoints already discovered, as the client has them.
func startFakeCloud(t *testing.T, f *fakeCloud) *ycsdk.SDK {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	f.addr = lis.Addr().String()

	srv := grpc.NewServer()
	endpoint.RegisterApiEndpointServiceServer(srv, fakeEndpoints{fakeCloud: f})
	organizationmanager.RegisterOrganizationServiceServer(srv, fakeOrganizations{fakeCloud: f})
	resourcemanager.RegisterCloudServiceServer(srv, fakeClouds{fakeCloud: f})
	resourcemanager.RegisterFolderServiceServer(srv, fakeFolders{fakeCloud: f})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	ctx := context.Background()
	sdk, err := ycsdk.Build(ctx, ycsdk.Config{Credentials: ycsdk.NewIAMTokenCredentials("fake"), Endpoint: f.addr, Plaintext: true})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sdk.Shutdown(ctx) })
	require.NoError(t, sdk.CheckEndpointConnection(ctx, ycsdk.ResourceManagementServiceID))
	return sdk
}

// An organization of the spec that is gone (resource-manager no longer knows
// it) is left out of the hierarchy with a warning rather than synced, which
// would fail every organization table of it on every sync.
func TestResourceHierarchySkipsGoneOrganization(t *testing.T) {
	sdk := startFakeCloud(t, &fakeCloud{
		organizations: []string{"org"},
		clouds:        map[string][]string{"org": {"cloud"}},
		folders:       map[string][]string{"cloud": {"folder"}},
	})
	var logs bytes.Buffer
	logger := zerolog.New(&logs)

	hierarchy, err := NewResourceHierarchy(context.Background(), logger, sdk, []string{"org", "gone"}, nil, nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"org"}, hierarchy.Organizations())
	assert.Equal(t, []ResourceHierarchyItem{{Organization: "org"}}, hierarchy.OrganizationRows())
	assert.Equal(t, []ResourceHierarchyItem{{Organization: "org", Cloud: "cloud"}}, hierarchy.CloudRows())
	assert.Equal(t, []ResourceHierarchyItem{{Organization: "org", Cloud: "cloud", Folder: "folder"}}, hierarchy.FolderRows())

	assert.Contains(t, logs.String(), `"level":"warn","id":"gone"`)
	assert.Contains(t, logs.String(), "Skipping organization: failed to list its clouds")
}
