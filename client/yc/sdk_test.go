package yc

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// flakyHealth fails the first attempt of every check with code, as a dropped
// connection or a busy service does, and passes the next one. The service
// name tells the checks apart.
type flakyHealth struct {
	grpc_health_v1.UnimplementedHealthServer
	code codes.Code

	mu   sync.Mutex
	seen map[string]bool
}

func (f *flakyHealth) Check(_ context.Context, req *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.seen[req.GetService()] {
		f.seen[req.GetService()] = true
		return nil, status.Error(f.code, "try again")
	}
	return &grpc_health_v1.HealthCheckResponse{Status: grpc_health_v1.HealthCheckResponse_SERVING}, nil
}

// Dozens of calls failing at once on one channel are all retried, where the
// default throttling of go-sdk retried only the first few.
func TestRetryManyConcurrentFailures(t *testing.T) {
	for _, code := range []codes.Code{codes.Unavailable, codes.ResourceExhausted} {
		t.Run(code.String(), func(t *testing.T) {
			lis, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)
			srv := grpc.NewServer()
			grpc_health_v1.RegisterHealthServer(srv, &flakyHealth{code: code, seen: map[string]bool{}})
			go func() { _ = srv.Serve(lis) }()
			t.Cleanup(srv.Stop)

			retries, err := retryDialOption(3)
			require.NoError(t, err)
			conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()), retries)
			require.NoError(t, err)
			t.Cleanup(func() { _ = conn.Close() })
			client := grpc_health_v1.NewHealthClient(conn)

			const calls = 40
			errs := make([]error, calls)
			var wg sync.WaitGroup
			for i := range calls {
				wg.Go(func() {
					_, errs[i] = client.Check(context.Background(), &grpc_health_v1.HealthCheckRequest{Service: fmt.Sprint("call-", i)})
				})
			}
			wg.Wait()
			for i, err := range errs {
				assert.NoError(t, err, "call %d", i)
			}
		})
	}
}
