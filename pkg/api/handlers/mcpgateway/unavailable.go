package mcpgateway

import (
	"net/http"

	mmmcpcomponent "github.com/obot-platform/mmmcp/component"
)

// compositeUnavailableResponse explains a vMCP component that failed discovery. Only a 503's detail is shown:
// Obot's tunnel bridge uses it to say a tunnel is disconnected, while other upstream bodies, such as a proxy's
// 502, can reveal internal addresses.
func compositeUnavailableResponse(w http.ResponseWriter, _ *http.Request, err *mmmcpcomponent.UnavailableError) {
	message := err.Error()
	if err.StatusCode == http.StatusServiceUnavailable && err.Detail != "" {
		message += ": " + err.Detail
	}
	http.Error(w, message, http.StatusServiceUnavailable)
}
