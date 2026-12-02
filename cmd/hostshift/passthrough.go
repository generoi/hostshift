package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// passthroughEnv names a second listener, as LISTEN=URL, forwarded untouched.
//
// The add-on uses it for Mailpit: a variant hostname is routed to this service
// and not to web, so `<variant>:8026` has nowhere else to go. An environment
// variable rather than a flag, because the compose file is not versioned with
// the `:latest` image and an older binary has to keep starting.
const passthroughEnv = "HOSTSHIFT_PASSTHROUGH"

// newPassthrough returns nil for an empty spec.
func newPassthrough(spec string) (*http.Server, error) {
	if spec == "" {
		return nil, nil
	}
	listen, target, _ := strings.Cut(spec, "=")
	up, err := url.Parse(target)
	if listen == "" || err != nil || up.Host == "" {
		return nil, fmt.Errorf("%s %q: want LISTEN=URL", passthroughEnv, spec)
	}
	return &http.Server{Addr: listen, Handler: &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(up)
			// Mailpit's websocket refuses an Origin that does not match Host.
			r.Out.Host = r.In.Host
		},
	}}, nil
}
