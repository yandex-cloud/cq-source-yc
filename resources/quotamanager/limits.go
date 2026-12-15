package quotamanager

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	"github.com/cloudquery/plugin-sdk/v4/transformers"
	"github.com/rs/zerolog"
	"github.com/yandex-cloud/cq-source-yc/client"
	"github.com/yandex-cloud/go-genproto/yandex/cloud/quotamanager/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type servicesCacher struct {
	responses sync.Map
}

func (sc *servicesCacher) Get(ctx context.Context, client *client.Client, resourceType client.ResourceType) ([]*quotamanager.Service, error) {
	if val, ok := sc.responses.Load(resourceType); ok {
		return val.([]*quotamanager.Service), nil
	}

	result, err := client.SDK.QuotaManager().QuotaLimit().ListServices(ctx, &quotamanager.ListServicesRequest{
		ResourceType: string(resourceType),
		// HACK: if services > 1000 this would work incorrectly
		PageSize: 1000,
	})
	if err != nil {
		return nil, err
	}

	sc.responses.Store(resourceType, result.Services)
	return result.Services, nil
}

var cacher = servicesCacher{}

type QuotaLimit struct {
	Resource *quotamanager.Resource
	*quotamanager.QuotaLimit
}

func QuotaLimits() *schema.Table {
	return &schema.Table{
		Name:        "yc_quotamanager_quota_limits",
		Description: `https://yandex.cloud/ru/docs/quota-manager/api-ref/grpc/QuotaLimit/list#yandex.cloud.quotamanager.v1.QuotaLimit`,
		Resolver:    fetchQuotaLimits,
		Transform: client.TransformWithStruct(&QuotaLimit{},
			transformers.WithUnwrapStructFields("Resource", "QuotaLimit"),
			transformers.WithPrimaryKeys("Resource.Id", "QuotaId"),
		),
		Multiplex: client.CombineMultiplex(client.OrganizationMultiplex(client.ServiceQuotaManager), client.CloudMultiplex(client.ServiceQuotaManager)),
	}
}

func fetchQuotaLimits(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- interface{}) error {
	c := meta.(*client.Client)

	if c.MultiplexedResourceId == "" {
		return fmt.Errorf("client must be multiplexed by resource hierarchy entity (multiplexed resource id is empty)")
	}
	if c.MultiplexedResourceType == "" {
		return fmt.Errorf("client must be multiplexed by resource hierarchy entity (multiplexed resource type is empty) ")
	}

	// HACK: artificial (resource, service) multiplex: (Organizations + Clouds) ✕ service (from API call).
	// Bad concurrency as CQ SDK limits apply per multiplexer entity – resource in our case,
	// so concurrency key would be (resource), hence if services count is big, it would be slow

	// Don't want to call rarely-changing response API per each org or cloud
	services, err := cacher.Get(ctx, c, c.MultiplexedResourceType)
	if err != nil {
		return fmt.Errorf("failed to fetch quota-enabled services for %s: %w", c.MultiplexedResourceType, err)
	}

	resource := &quotamanager.Resource{
		Id:   c.MultiplexedResourceId,
		Type: string(c.MultiplexedResourceType),
	}

	var errs []serviceError
	for _, service := range services {
		it := c.SDK.QuotaManager().QuotaLimit().QuotaLimitIterator(ctx, &quotamanager.ListQuotaLimitsRequest{
			Resource: resource,
			Service:  service.Id,
		})

		for it.Next() {
			res <- &QuotaLimit{
				Resource:   resource,
				QuotaLimit: it.Value(),
			}
		}

		if err := it.Error(); err != nil {
			// continue iterating because of artificial multiplex
			errs = append(errs, serviceError{service: service.Id, err: err})
		}
	}

	return joinServiceErrors(c.Logger, errs)
}

type serviceError struct {
	service string
	err     error
}

// joinServiceErrors returns the errors of the services whose quotas could not
// be read, each with the id of its service: the error of a service says
// nothing about the others, and without the id it cannot be told which one
// failed. The services skipped as expected (serviceSkipped) are logged as one
// warning instead.
//
// Were they returned too, the table would fail for every cloud: the client
// classifies a joined error as expected only if all of its errors are, and
// each cloud has a service or two it cannot see.
func joinServiceErrors(logger zerolog.Logger, errs []serviceError) error {
	var failed []error
	skipped := zerolog.Dict()
	var nSkipped int
	for _, e := range errs {
		if code, ok := serviceSkipped(e.err); ok {
			skipped.Str(e.service, code.String())
			nSkipped++
			continue
		}
		failed = append(failed, fmt.Errorf("service %s: %w", e.service, e.err))
	}
	if nSkipped > 0 {
		logger.Warn().
			Str("table", "yc_quotamanager_quota_limits").
			Dict("services", skipped).
			Msg("quota limits skipped for services")
	}
	return errors.Join(failed...)
}

// serviceSkipped returns why the quotas of a service are not read, if they
// are not expected to be: the client cannot see them (client.ExpectedCode,
// e.g. a cloud with no backup providers) or the service, although listed for
// the resource type, has no quotas of the resource ("Service 'search-api' is
// not supported").
func serviceSkipped(err error) (codes.Code, bool) {
	if code, ok := client.ExpectedCode(err); ok {
		return code, true
	}
	if s, ok := status.FromError(err); ok && s.Code() == codes.InvalidArgument && strings.HasSuffix(s.Message(), " is not supported") {
		return codes.InvalidArgument, true
	}
	return codes.OK, false
}
