package mcstatus

import (
	"net/url"
	"strconv"
)

// setTimeoutParam sets the timeout query parameter in seconds, and leaves it out when it is zero so that the API uses its default.
func setTimeoutParam(params *url.Values, seconds float64) {
	if seconds > 0 {
		params.Set("timeout", strconv.FormatFloat(seconds, 'f', -1, 64))
	}
}
