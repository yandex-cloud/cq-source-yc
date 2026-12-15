package quotamanager

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// The errors are the ones the services return for the clouds we sync.
var (
	noBackupProviders = status.Error(codes.NotFound, "The specified cloud has no activated backup providers. Please, active provider and try again.")
	deniedQuotas      = status.Error(codes.PermissionDenied, "Permission 'security-deck.quotas.get' to the resource-manager.cloud 'b1g' was denied for service account 'aje'")
	notSupported      = status.Error(codes.InvalidArgument, "Service 'search-api' is not supported")
	unavailable       = status.Error(codes.Unavailable, "Unavailable")
)

func TestServiceSkipped(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		skip bool
		code codes.Code
	}{
		"no backup providers": {err: noBackupProviders, skip: true, code: codes.NotFound},
		"permission denied":   {err: deniedQuotas, skip: true, code: codes.PermissionDenied},
		"not supported":       {err: notSupported, skip: true, code: codes.InvalidArgument},
		"other invalid":       {err: status.Error(codes.InvalidArgument, "Invalid resource id")},
		"unavailable":         {err: unavailable},
		"canceled":            {err: status.Error(codes.Canceled, "context canceled")},
	} {
		t.Run(name, func(t *testing.T) {
			code, ok := serviceSkipped(tc.err)
			assert.Equal(t, tc.skip, ok)
			if tc.skip {
				assert.Equal(t, tc.code, code)
			}
		})
	}
}

func TestJoinServiceErrors(t *testing.T) {
	var buf bytes.Buffer
	err := joinServiceErrors(zerolog.New(&buf), []serviceError{
		{service: "backup", err: noBackupProviders},
		{service: "compute", err: unavailable},
		{service: "search-api", err: notSupported},
		{service: "security-deck", err: deniedQuotas},
		{service: "vpc", err: unavailable},
	})

	require.Error(t, err)
	assert.Equal(t, "service compute: rpc error: code = Unavailable desc = Unavailable\nservice vpc: rpc error: code = Unavailable desc = Unavailable", err.Error())
	assert.ErrorIs(t, err, unavailable)

	var line struct {
		Level    string            `json:"level"`
		Table    string            `json:"table"`
		Services map[string]string `json:"services"`
	}
	require.NoError(t, json.Unmarshal(buf.Bytes(), &line))
	assert.Equal(t, "warn", line.Level)
	assert.Equal(t, "yc_quotamanager_quota_limits", line.Table)
	assert.Equal(t, map[string]string{
		"backup":        "NotFound",
		"search-api":    "InvalidArgument",
		"security-deck": "PermissionDenied",
	}, line.Services)
}

func TestJoinServiceErrorsAllSkipped(t *testing.T) {
	var buf bytes.Buffer
	err := joinServiceErrors(zerolog.New(&buf), []serviceError{
		{service: "backup", err: noBackupProviders},
		{service: "security-deck", err: deniedQuotas},
	})

	assert.NoError(t, err)
	assert.Contains(t, buf.String(), "quota limits skipped for services")
}

func TestJoinServiceErrorsNone(t *testing.T) {
	var buf bytes.Buffer
	assert.NoError(t, joinServiceErrors(zerolog.New(&buf), nil))
	assert.Empty(t, buf.String())
}
