package datalens

import (
	"context"
	"errors"
	"net/http"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	"github.com/cloudquery/plugin-sdk/v4/transformers"
	"github.com/yandex-cloud/cq-source-yc/client"
	"github.com/yandex-cloud/cq-source-yc/client/yc/datalens"
)

func entriesTable(name string, scope datalens.EntryScope) *schema.Table {
	return &schema.Table{
		Name:        name,
		Description: `DataLens entries with scope=` + string(scope) + `. https://yandex.cloud/ru/docs/datalens/operations/api-start`,
		Multiplex:   client.OrganizationMultiplex(client.ServiceDataLens),
		Resolver:    fetchEntries(scope),
		Transform:   client.TransformWithStruct(&datalens.Entry{}, transformers.WithPrimaryKeys("EntryId")),
		Columns: schema.ColumnList{
			client.OrganiztionIdColumn,
		},
	}
}

func fetchEntries(scope datalens.EntryScope) schema.TableResolver {
	return func(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
		c := meta.(*client.Client)

		pageSize := 200 // API maximum
		includeAll := true
		argScope := datalens.GetEntriesV2ArgsScope(scope)
		args := datalens.GetEntriesV2Args{
			Scope:                  &argScope,
			PageSize:               &pageSize,
			IncludeData:            &includeAll,
			IncludeLinks:           &includeAll,
			IncludePermissionsInfo: &includeAll,
		}
		for {
			entries, nextPageToken, err := c.Datalens.GetEntries(ctx, c.OrganizationId, args)
			if err != nil {
				var apiErr *datalens.APIError
				if errors.As(err, &apiErr) && (apiErr.StatusCode == http.StatusForbidden || apiErr.StatusCode == http.StatusNotFound) {
					// The organization has no DataLens instance or we have no access to it
					c.Logger.Warn().Int("status", apiErr.StatusCode).Str("scope", string(scope)).Str("body", apiErr.Body).Msg("skipping DataLens entries")
					return nil
				}
				return err
			}

			for i := range entries {
				res <- &entries[i]
			}

			if nextPageToken == "" {
				return nil
			}
			args.PageToken = &nextPageToken
		}
	}
}

func Folders() *schema.Table {
	return entriesTable("yc_datalens_folders", datalens.EntryScopeFolder)
}

func Datasets() *schema.Table {
	return entriesTable("yc_datalens_datasets", datalens.EntryScopeDataset)
}

func Dashboards() *schema.Table {
	return entriesTable("yc_datalens_dashboards", datalens.EntryScopeDash)
}

func Widgets() *schema.Table {
	return entriesTable("yc_datalens_widgets", datalens.EntryScopeWidget)
}

func Reports() *schema.Table {
	return entriesTable("yc_datalens_reports", datalens.EntryScopeReport)
}
