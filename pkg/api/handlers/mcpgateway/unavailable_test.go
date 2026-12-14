package mcpgateway

import (
	"net/http"
	"net/http/httptest"
	"testing"

	mmmcpcomponent "github.com/obot-platform/mmmcp/component"
)

func TestCompositeUnavailableResponse(t *testing.T) {
	tests := []struct {
		name string
		err  *mmmcpcomponent.UnavailableError
		want string
	}{
		{
			name: "tunnel bridge 503 detail is shown",
			err: &mmmcpcomponent.UnavailableError{
				Component:  "deepwiki",
				StatusCode: http.StatusServiceUnavailable,
				Detail:     `tunnel "Office" is not connected`,
			},
			want: "component \"deepwiki\" unavailable: 503 Service Unavailable: tunnel \"Office\" is not connected\n",
		},
		{
			name: "other statuses omit detail",
			err: &mmmcpcomponent.UnavailableError{
				Component:  "proxy",
				StatusCode: http.StatusBadGateway,
				Detail:     "dial tcp 10.42.3.17:8080: connect: connection refused",
			},
			want: "component \"proxy\" unavailable: 502 Bad Gateway\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			compositeUnavailableResponse(recorder, httptest.NewRequest(http.MethodPost, "/", nil), tt.err)
			if recorder.Code != http.StatusServiceUnavailable {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
			}
			if got := recorder.Body.String(); got != tt.want {
				t.Errorf("body = %q, want %q", got, tt.want)
			}
		})
	}
}
