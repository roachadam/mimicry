package headerorder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/net/http/httpguts"

	"github.com/roachadam/mimicry/internal/weburl"
	"github.com/roachadam/mimicry/profile"
)

// hopByHop are the connection-level headers HTTP/2 and HTTP/3 never carry
// (RFC 9113, 8.2.2; RFC 9114, 4.2).
var hopByHop = map[string]bool{
	"connection":        true,
	"proxy-connection":  true,
	"keep-alive":        true,
	"transfer-encoding": true,
	"upgrade":           true,
	"host":              true,
}

func skipHopByHop(name string) bool {
	return hopByHop[name]
}

// Request is a request's head as HTTP/2 and HTTP/3 send it (BuildRequest)
// but for its fields: its pseudo-header values, its plan, and whether it
// sends content-length: 0. The fields are kept apart so that those in a
// caller's stack buffer stay there.
type Request struct {
	Method, Authority, Scheme, Path string
	// Plan is the request's (PlanFrom), nil without one.
	Plan *Plan
	// Empty reports a request without a body that sends content-length: 0
	// (Plan.ZeroContentLength).
	Empty bool
}

// RequestOptions are what HTTP/2 and HTTP/3 give BuildRequest.
type RequestOptions struct {
	// Prefix starts each error ("h2", "h3").
	Prefix string
	// Method, when not empty, is sent in place of the request's
	// (extended CONNECT).
	Method string
	// Headers is the list a request without a plan takes: the profile's.
	Headers []profile.Header
	// Length is the body's (BodyLength): 0 for none, -1 when unknown.
	Length int64
	// NoEmpty never sends content-length: 0, whatever the plan says
	// (extended CONNECT).
	NoEmpty bool
}

// BuildRequest builds req's head and starts its fields, appended to dst:
// the pseudo-header values checked, content-length from o.Length and the
// plan, then the plan's list (o.Headers without one) through Build and
// ToEnd. The caller changes the fields as its protocol needs (HTTP/3's
// Drop and alt-used), then passes them to FinishRequest.
func BuildRequest(dst []Field, req *http.Request, o RequestOptions) (Request, []Field, error) {
	method := req.Method
	if method == "" {
		method = http.MethodGet
	}

	if o.Method != "" {
		method = o.Method
	}

	if !httpguts.ValidHeaderFieldName(method) {
		return Request{}, nil, fmt.Errorf("%s: invalid method %q", o.Prefix, method)
	}

	host := req.Host
	if host == "" {
		host = req.URL.Host
	}

	// "h:" is "h" with the scheme's default port, as browsers write it.
	host = strings.TrimSuffix(host, ":")
	if !httpguts.ValidHostHeader(host) {
		return Request{}, nil, fmt.Errorf("%s: invalid host %q", o.Prefix, host)
	}

	path := weburl.RequestURI(req.URL)
	if (!strings.HasPrefix(path, "/") && path != "*") || !httpguts.ValidHeaderFieldValue(path) {
		return Request{}, nil, fmt.Errorf("%s: invalid path %q", o.Prefix, path)
	}

	plan := PlanFrom(req.Context())
	r := Request{
		Method:    method,
		Authority: host,
		Scheme:    req.URL.Scheme,
		Path:      path,
		Plan:      plan,
		Empty:     o.Length == 0 && !o.NoEmpty && plan != nil && plan.ZeroContentLength,
	}

	// A body's length is the one declared, never the caller's header:
	// unknown, or not sent by the browser, it is none, not even a profile
	// default. Without a body, the plan says whether the browser sends
	// content-length: 0 (profile.EmptyBody).
	var sets []Set

	switch {
	case o.Length != 0:
		set := Set{
			Name: "content-length",
		}
		if o.Length > 0 && (plan == nil || !plan.NoContentLength) {
			set.Value = strconv.FormatInt(o.Length, 10)
		}

		sets = []Set{
			set,
		}

	case r.Empty:
		sets = []Set{
			{
				Name:  "content-length",
				Value: "0",
			},
		}
	}

	list := o.Headers

	var (
		table  *profile.HeaderTable
		ownRun bool
	)

	if plan != nil {
		list, table, ownRun = plan.Headers, plan.Table, plan.OwnRun
	}

	fields := Build(dst, list, WithoutFraming(req.Header), sets, skipHopByHop, table, ownRun)
	if r.Empty && plan.ZeroContentLengthLast {
		fields = ToEnd(fields, "content-length")
	}

	return r, fields, nil
}

// FinishRequest applies the placements ctx carries (PlacementsFrom) to a
// request's fields (BuildRequest), then checks each: one not valid on the
// wire is an error, as in net/http, starting with prefix
// (RequestOptions.Prefix).
func FinishRequest(ctx context.Context, fields []Field, prefix string) ([]Field, error) {
	fields, err := Place(fields, PlacementsFrom(ctx))
	if err != nil {
		return nil, err
	}

	for _, f := range fields {
		if err := CheckField(prefix, f.Name, f.Value); err != nil {
			return nil, err
		}
	}

	return fields, nil
}

// CheckField fails, its error starting with prefix ("h2", "h3"), for a
// header field not valid on the wire.
func CheckField(prefix, name, value string) error {
	if !httpguts.ValidHeaderFieldName(name) {
		return fmt.Errorf("%s: invalid header field name %q", prefix, name)
	}

	if !httpguts.ValidHeaderFieldValue(value) {
		// The value is not quoted: it may be a secret.
		return fmt.Errorf("%s: invalid value for header field %q", prefix, name)
	}

	return nil
}

// Pseudo returns the value of the pseudo-header name, "" for one r lacks.
func (r *Request) Pseudo(name string) string {
	switch name {
	case ":method":
		return r.Method
	case ":authority":
		return r.Authority
	case ":scheme":
		return r.Scheme
	case ":path":
		return r.Path
	}

	return ""
}

// AppendPseudo appends r's pseudo-headers, named in order, to dst, a
// codec's field list.
func AppendPseudo[F ~struct{ Name, Value string }](dst []F, r *Request, order []string) []F {
	for _, name := range order {
		dst = append(dst, F{
			Name:  name,
			Value: r.Pseudo(name),
		})
	}

	return dst
}

// AppendFields appends fields to dst, a codec's field list: a cookie with
// its crumbs (Crumbs) rejoined, or one field per crumb when split (RFC
// 9113, 8.2.3), as browsers send.
func AppendFields[F ~struct{ Name, Value string }](dst []F, fields []Field, split bool) []F {
	for _, f := range fields {
		if f.Name == "cookie" {
			crumbs := Crumbs(f.Value)
			if split {
				for _, crumb := range crumbs {
					dst = append(dst, F{
						Name:  f.Name,
						Value: crumb,
					})
				}

				continue
			}

			f.Value = strings.Join(crumbs, "; ")
		}

		dst = append(dst, F{
			Name:  f.Name,
			Value: f.Value,
		})
	}

	return dst
}

// BodyLength is the length of req's body as HTTP/2 and HTTP/3 send it: 0
// for none, -1 when unknown (as in net/http, a body with ContentLength 0).
func BodyLength(req *http.Request) int64 {
	if req.Body == nil || req.Body == http.NoBody {
		return 0
	}

	if req.ContentLength <= 0 {
		return -1
	}

	return req.ContentLength
}

// CloseBody closes req's body, if it has one.
func CloseBody(req *http.Request) {
	if req.Body != nil {
		_ = req.Body.Close()
	}
}

// HasMore reports whether body, read up to its declared length, has bytes
// left, reading at most one into probe.
func HasMore(body io.Reader, probe []byte) (bool, error) {
	for {
		n, err := body.Read(probe)
		if n > 0 {
			return true, nil
		}

		if errors.Is(err, io.EOF) {
			return false, nil
		}

		if err != nil {
			return false, err
		}
	}
}
