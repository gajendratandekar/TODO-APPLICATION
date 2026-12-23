package transport_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// metrics returns the text of GET /metrics, asked for without a token.
func (a app) metrics(t *testing.T) string {
	t.Helper()
	response, err := http.Get(a.url + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET /metrics: %d %s", response.StatusCode, body)
	}
	return string(body)
}

func wantLines(t *testing.T, text string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if !strings.Contains(text, line+"\n") {
			t.Errorf("no line %q in:\n%s", line, text)
		}
	}
}

func TestMetricsCountRequestsByRouteAndStatus(t *testing.T) {
	a := newApp(t)

	a.post(t, "/v1/auth/register", `{"email":"bob@example.com","password":"password123"}`)
	a.post(t, "/v1/auth/login", `{"email":"bob@example.com","password":"wrongpassword"}`)

	wantLines(t, a.metrics(t),
		`http_requests_total{method="POST",route="/v1/auth/register",status="201"} 1`,
		`http_requests_total{method="POST",route="/v1/auth/login",status="401"} 1`,
		`http_request_duration_seconds_count{method="POST",route="/v1/auth/login",status="401"} 1`,
	)
}

func TestMetricsHoldNoRawPathsAndDoNotCountThemselves(t *testing.T) {
	a := newApp(t)

	a.post(t, "/v1/auth/register", `{"email":"bob@example.com","password":"password123"}`)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/v1/users/bob@example.com"},
		{http.MethodGet, "/v1/todos/5f0c6a1e-2d7b-4a52-9d55-000000000001"},
		{http.MethodGet, "/v1/auth/login"}, // wrong method
		{"BOB.EXAMPLE", "/health"},         // a made-up method
	} {
		request, err := http.NewRequest(c.method, a.url+c.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
	}
	a.metrics(t)
	text := a.metrics(t)

	wantLines(t, text,
		`http_requests_total{method="GET",route="other",status="404"} 2`,
		`http_requests_total{method="GET",route="other",status="405"} 1`,
		`http_requests_total{method="other",route="other",status="405"} 1`,
	)
	for _, secret := range []string{"bob@", "BOB.", "5f0c6a1e", "/v1/users", "/metrics"} {
		if strings.Contains(text, secret) {
			t.Errorf("the metrics hold %q:\n%s", secret, text)
		}
	}
}
