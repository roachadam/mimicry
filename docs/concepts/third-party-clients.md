# With your HTTP library

`mimicry.Transport` is an `http.RoundTripper`, so any Go HTTP library that
takes one sends through mimicry without a plugin. Go's own `net/http` client
needs no adapter (`mimicry.NewClient` returns a `*http.Client`). The
examples below use Colly and resty; they live here rather than in
`example_test.go` so the library's `go.mod` does not gain those modules.

The examples use `profiles.ChromeMacOS()`. For a real site leave
`RootCAs` and `DialContext` nil; test code points them at a local stand-in
(see the runnable examples in [`example_test.go`](../../example_test.go)).

## Requests are page loads unless you say otherwise

A `Transport` sends plain `*http.Request`s as navigations: the browser's
top-level page load. Third-party libraries build requests themselves and do
not set mimicry's request kind, so wrapping the transport marks them as
`fetch()` calls (or whichever kind the library's traffic is: `XHR`,
`Image`, `Script`, ...):

```go
// A RoundTripper that sends every request as a fetch() from the transport's
// last navigation.
type asFetch struct{ http.RoundTripper }

func (t asFetch) RoundTrip(req *http.Request) (*http.Response, error) {
	return t.RoundTripper.RoundTrip(mimicry.As(req, mimicry.Fetch))
}
```

Use `mimicry.Transport` directly for page loads and wrap it for API calls.

## Colly

Colly's `Collector.WithTransport` takes any `http.RoundTripper`:

```go
collector := colly.NewCollector()
collector.WithTransport(asFetch{transport}) // or transport for page loads
collector.OnHTML("title", func(e *colly.HTMLElement) {
	fmt.Println(e.Text)
})
if err := collector.Visit("https://www.shop.example/p/42"); err != nil {
	log.Fatal(err)
}
```

## resty

resty's `Client.SetTransport` takes an `http.RoundTripper` too:

```go
client := resty.New().SetTransport(asFetch{transport})
resp, err := client.R().
	SetHeader("Accept", "application/json").
	Get("https://www.shop.example/api/stock/42")
if err != nil {
	log.Fatal(err)
}
fmt.Println(resp.Status(), resp.String())
```

## Cookies, proxies and timeouts

- **Cookies:** with `NewTransport`, mimicry sends no cookie jar of its own
  (it is a transport, not a client). Colly and resty keep their own jars and
  send a `Cookie` header, which mimicry passes through; mimicry's
  `Config.Cookies` jar is used only when the request has no `Cookie` header.
  Use `mimicry.NewClient` when you want mimicry's browser cookie rules.
- **Proxies:** `Config.Proxy` chooses the proxy for every request, as in
  `http.Transport`; a library's own proxy option does not reach mimicry.
- **Timeouts:** bound the library's `http.Client.Timeout` or the request's
  context; `Config.Timeout` is only used by `NewClient`, and `Config.DialTimeout`
  bounds each connect and handshake.
- **Headers:** the library's headers pass through as caller headers where
  mimicry lets a page set them; the browser's defaults are used elsewhere.
  A `User-Agent` the library sets overrides the profile's; leave it unset for
  the browser's.
