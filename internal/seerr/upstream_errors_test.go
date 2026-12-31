package seerr

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prairie-server/prairie-plugin-sdk/pkg/pluginsdk/httpclient"
)

// clientReplying returns a client whose server answers every path with the
// given status and body.
func clientReplying(t *testing.T, status int, body string) *httpclient.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return httpclient.New(srv.URL, "k", nil)
}

func TestMeRequiresAnAuthenticatedUser(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{name: "user", status: http.StatusOK, body: `{"id":1}`},
		{name: "login wall", status: http.StatusOK, body: `{"message":"sign in"}`, wantErr: true},
		{name: "rejected key", status: http.StatusForbidden, body: `{}`, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Me(context.Background(), clientReplying(t, tc.status, tc.body))
			if (err != nil) != tc.wantErr {
				t.Fatalf("Me error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestClientCallsReturnUpstreamStatus(t *testing.T) {
	ctx := context.Background()
	for name, call := range map[string]func(*httpclient.Client) (bool, error){
		"CreateRequest": func(c *httpclient.Client) (bool, error) {
			got, err := CreateRequest(ctx, c, CreateRequestBody{MediaType: "movie", MediaID: 42})
			return got == nil, err
		},
		"GetRequest": func(c *httpclient.Client) (bool, error) {
			got, err := GetRequest(ctx, c, 7)
			return got == nil, err
		},
		"FindExistingRequest": func(c *httpclient.Client) (bool, error) {
			got, err := FindExistingRequest(ctx, c, "movie", 42, false, nil)
			return got == nil, err
		},
		"ListServers": func(c *httpclient.Client) (bool, error) {
			got, err := ListServers(ctx, c, ServiceRadarr)
			return got == nil, err
		},
		"FindUserByEmail": func(c *httpclient.Client) (bool, error) {
			got, err := FindUserByEmail(ctx, c, "a@example.com")
			return got == nil, err
		},
		"CreateUser": func(c *httpclient.Client) (bool, error) {
			got, err := CreateUser(ctx, c, "a@example.com", PermRequest)
			return got == nil, err
		},
	} {
		t.Run(name, func(t *testing.T) {
			empty, err := call(clientReplying(t, http.StatusConflict, `{"message":"no"}`))
			var statusErr *httpclient.StatusError
			if !errors.As(err, &statusErr) || statusErr.StatusCode != http.StatusConflict {
				t.Fatalf("error = %v, want a 409 StatusError", err)
			}
			if !empty {
				t.Fatal("a failed call must not return a result")
			}
		})
	}
}

func TestSelectExistingRequestPrefersActiveThenNewest(t *testing.T) {
	req := func(id, status int) MediaRequest {
		return MediaRequest{ID: id, Status: status, Media: MediaInfo{TMDBID: 42, MediaType: "movie"}}
	}
	const unknownStatus = 99
	for _, tc := range []struct {
		name     string
		requests []MediaRequest
		want     int
	}{
		{"active over newer completed", []MediaRequest{req(9, StatusRequestCompleted), req(1, StatusRequestPending)}, 1},
		{"completed over newer failed", []MediaRequest{req(9, StatusRequestFailed), req(2, StatusRequestCompleted)}, 2},
		{"failed over newer unknown", []MediaRequest{req(9, unknownStatus), req(3, StatusRequestFailed)}, 3},
		{"newest of equals", []MediaRequest{req(4, StatusRequestApproved), req(6, StatusRequestPending), req(5, StatusRequestApproved)}, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := selectExistingRequest(tc.requests, "movie", 42, false, nil)
			if got == nil || got.ID != tc.want {
				t.Fatalf("selected %+v, want id %d", got, tc.want)
			}
		})
	}
}
