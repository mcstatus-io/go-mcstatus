package mcstatus

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// SendVoteOptions is the vote to send. Username and either Token or PublicKey are required, and any other field
// left at its zero value takes the API's default.
type SendVoteOptions struct {
	Timeout     float64
	Username    string
	UUID        string
	ServiceName string
	Timestamp   time.Time
	Token       string
	PublicKey   string
	IP          string
}

func SendVote(host string, port uint16, options ...SendVoteOptions) error {
	var opts SendVoteOptions

	if len(options) > 0 {
		opts = options[0]
	}

	params := &url.Values{}
	params.Set("host", host)
	params.Set("port", strconv.FormatUint(uint64(port), 10))
	setTimeoutParam(params, opts.Timeout)
	params.Set("username", opts.Username)

	if len(opts.UUID) > 0 {
		params.Set("uuid", opts.UUID)
	}

	if len(opts.ServiceName) > 0 {
		params.Set("serviceName", opts.ServiceName)
	}

	if !opts.Timestamp.IsZero() {
		params.Set("timestamp", opts.Timestamp.Format(time.RFC3339))
	}

	if len(opts.Token) > 0 {
		params.Set("token", opts.Token)
	}

	if len(opts.PublicKey) > 0 {
		params.Set("publickey", opts.PublicKey)
	}

	if len(opts.IP) > 0 {
		params.Set("ip", opts.IP)
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/vote?%s", baseURL, params.Encode()), nil)

	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", fmt.Sprintf("go-mcstatus %s", version))

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("mcstatus: unexpected status code: %d", resp.StatusCode)
	}

	return nil
}
