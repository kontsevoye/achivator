package portalapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/kontsevoye/achivator/internal/config"
)

func TestLoadAchievementsBuildsExpectedRequest(t *testing.T) {
	var sawRequest bool
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		sawRequest = true
		if r.Method != http.MethodGet {
			t.Fatalf("Method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/team/achievesAjax/dockPopup/" {
			t.Fatalf("Path = %s, want dockPopup path", r.URL.Path)
		}
		if r.URL.Query().Get("staff_id") != "1000001" ||
			r.URL.Query().Get("_ajax") != "1" {
			t.Fatalf("Query = %s, want staff_id/_ajax", r.URL.RawQuery)
		}
		if got := r.URL.Query().Get("company_id"); got != "27" {
			t.Fatalf("company_id = %q, want 27 from cookie", got)
		}
		assertQueryParamAbsent(t, r, "search_id")
		assertSharedHeaders(t, r)

		body, err := json.Marshal(AchievementsResponse{
			HTML:   `<div class="achieves-dock-item" data-id="42"></div>`,
			Status: true,
			Title:  "Reward Test User",
		})
		if err != nil {
			t.Fatalf("json.Marshal returned error: %v", err)
		}

		return jsonResponse(http.StatusOK, string(body)), nil
	})}

	client := NewClient(httpClient)

	response, err := client.LoadAchievements(context.Background(), testConfig())
	if err != nil {
		t.Fatalf("LoadAchievements returned error: %v", err)
	}
	if !sawRequest {
		t.Fatal("server did not receive request")
	}
	if response.Title != "Reward Test User" {
		t.Fatalf("Title = %q, want Reward Test User", response.Title)
	}
}

func TestLoadAchievementsAcceptsJSONWithHTMLContentType(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return htmlResponse(http.StatusOK, `{"status":true,"html":"<div class='achieves-dock-item' data-id='42'></div>"}`), nil
	})})

	got, err := client.LoadAchievements(context.Background(), testConfig())
	if err != nil || !strings.Contains(got.HTML, "achieves-dock-item") {
		t.Fatalf("LoadAchievements = %+v, %v; want the popup", got, err)
	}
}

func TestLoadAchievementsDistinguishesHTTPFailures(t *testing.T) {
	for _, tc := range []struct {
		code    int
		want    string
		expired bool
	}{
		{http.StatusUnauthorized, "401", true},
		{http.StatusForbidden, "403", false},
		{http.StatusNotFound, "404", false},
	} {
		t.Run(tc.want, func(t *testing.T) {
			client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return htmlResponse(tc.code, "<html>error</html>"), nil
			})})
			_, err := client.LoadAchievements(context.Background(), testConfig())
			if err == nil || !strings.Contains(err.Error(), tc.want) || errors.Is(err, ErrSessionExpired) != tc.expired {
				t.Fatalf("LoadAchievements error = %v, want HTTP %d, expired=%t", err, tc.code, tc.expired)
			}
		})
	}
}

func TestLoadAchievementsReturnsReadableErrorForHTML(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return htmlResponse(http.StatusOK, `<!doctype html><html><body>login</body></html>`), nil
	})}

	client := NewClient(httpClient)

	_, err := client.LoadAchievements(context.Background(), testConfig())
	if err == nil {
		t.Fatal("LoadAchievements returned nil error")
	}
	if errors.Is(err, ErrSessionExpired) || !strings.Contains(err.Error(), "HTML") ||
		!strings.Contains(err.Error(), "--cookie") ||
		!strings.Contains(err.Error(), "--simpleToken") {
		t.Fatalf("Error = %q, want readable expired session message", err)
	}
	if strings.Contains(err.Error(), "invalid character") ||
		strings.Contains(err.Error(), "<!doctype") {
		t.Fatalf("Error = %q, want no raw JSON/HTML decoding details", err)
	}
}

func TestSearchEmployeesBuildsExpectedRequestAndParsesResults(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet {
			t.Fatalf("Method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/workgroup/ajax/searchEmployees/" {
			t.Fatalf("Path = %s, want searchEmployees path", r.URL.Path)
		}
		if r.URL.Query().Get("search[q]") != "alex" ||
			r.URL.Query().Get("_ajax") != "1" {
			t.Fatalf("Query = %s, want search[q]/_ajax", r.URL.RawQuery)
		}
		assertQueryParamAbsent(t, r, "company_id")
		assertQueryParamAbsent(t, r, "search_id")
		assertSearchHeaders(t, r)

		body, err := json.Marshal(struct {
			Status bool   `json:"status"`
			HTML   string `json:"html"`
		}{
			Status: true,
			HTML: `<div class="worker-popup-span" data-id="1000001">
				<a class="worker-user-name ellipsis">Alex<br />Example</a>
				<span class="worker-user-post ellipsis">Example Engineer&nbsp;</span>
			</div>`,
		})
		if err != nil {
			t.Fatalf("json.Marshal returned error: %v", err)
		}

		return jsonResponse(http.StatusOK, string(body)), nil
	})}

	client := NewClient(httpClient)

	employees, err := client.SearchEmployees(context.Background(), testConfig(), "alex")
	if err != nil {
		t.Fatalf("SearchEmployees returned error: %v", err)
	}

	if len(employees) != 1 ||
		employees[0].ID != 1000001 ||
		employees[0].Name != "Alex Example" ||
		employees[0].Post != "Example Engineer" {
		t.Fatalf("Employees = %#v, want parsed synthetic result", employees)
	}
}

func TestSendAchievementBuildsExpectedRequest(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost {
			t.Fatalf("Method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/team/achievesAjax/dock/" {
			t.Fatalf("Path = %s, want dock path", r.URL.Path)
		}
		if contentType := r.Header.Get("Content-Type"); contentType != "application/x-www-form-urlencoded" {
			t.Fatalf("Content-Type = %q, want application/x-www-form-urlencoded", contentType)
		}
		assertSharedHeaders(t, r)
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm returned error: %v", err)
		}
		if r.Form.Get("comment") != "" ||
			r.Form.Get("staff_id") != "1000001" ||
			r.Form.Get("achieve_id") != "42" ||
			r.Form.Get("_ajax") != "1" {
			t.Fatalf("Form = %v, want comment/staff_id/achieve_id/_ajax", r.Form)
		}

		return jsonResponse(http.StatusOK, `{"status":true,"title":"OK"}`), nil
	})}

	client := NewClient(httpClient)

	result, err := client.SendAchievement(context.Background(), testConfig(), 42)
	if err != nil {
		t.Fatalf("SendAchievement returned error: %v", err)
	}
	if result.StatusCode != http.StatusOK || !result.Status || result.Title != "OK" {
		t.Fatalf("Result = %+v, want successful OK result", result)
	}
	if strings.TrimSpace(string(result.RawBody)) != `{"status":true,"title":"OK"}` {
		t.Fatalf("RawBody = %q, want raw JSON response", string(result.RawBody))
	}
}

func TestSendAchievementReadsPortalErrorTitle(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusNotFound, `{"error":{"code":404,"title":"Страница не найдена"}}`), nil
	})})
	result, err := client.SendAchievement(context.Background(), testConfig(), 42)
	if err != nil || result.StatusCode != 404 || result.Title != "Страница не найдена" || result.Status {
		t.Fatalf("unexpected failure result: %+v, err = %v", result, err)
	}
}

func TestSendAchievementReturnsReadableErrorForExpiredSessionHTML(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return htmlResponse(http.StatusOK, `<!doctype html><html><body>login</body></html>`), nil
	})}

	client := NewClient(httpClient)

	_, err := client.SendAchievement(context.Background(), testConfig(), 42)
	if err == nil {
		t.Fatal("SendAchievement returned nil error")
	}
	if !strings.Contains(err.Error(), "session expired") ||
		!strings.Contains(err.Error(), "--cookie") ||
		!strings.Contains(err.Error(), "--simpleToken") {
		t.Fatalf("Error = %q, want readable expired session message", err)
	}
	if strings.Contains(err.Error(), "invalid character") ||
		strings.Contains(err.Error(), "<!doctype") {
		t.Fatalf("Error = %q, want no raw JSON/HTML decoding details", err)
	}
}

func assertSharedHeaders(t *testing.T, r *http.Request) {
	t.Helper()

	if !strings.Contains(r.Header.Get("User-Agent"), "Chrome/146.0.0.0") {
		t.Fatalf("User-Agent = %q, want Chrome-like header", r.Header.Get("User-Agent"))
	}
	if r.Header.Get("Referer") != "https://example.com/workgroup/?employee=1000001" {
		t.Fatalf("Referer = %q, want employee referer", r.Header.Get("Referer"))
	}
	if r.Header.Get("Origin") != "https://example.com" {
		t.Fatalf("Origin = %q, want portal origin", r.Header.Get("Origin"))
	}
	if r.Header.Get("Accept-Language") != "ru,en;q=0.9,cy;q=0.8" {
		t.Fatalf("Accept-Language = %q, want expected value", r.Header.Get("Accept-Language"))
	}
	if r.Header.Get("Accept") != "application/json, text/javascript, */*; q=0.01" {
		t.Fatalf("Accept = %q, want expected value", r.Header.Get("Accept"))
	}
	if r.Header.Get("X-Simple-Token") != "token" {
		t.Fatalf("X-Simple-Token = %q, want token", r.Header.Get("X-Simple-Token"))
	}
	if r.Header.Get("Cookie") != "s_company_id=27; cookie=value" {
		t.Fatalf("Cookie = %q, want original cookie with company id", r.Header.Get("Cookie"))
	}
}

func assertSearchHeaders(t *testing.T, r *http.Request) {
	t.Helper()

	if !strings.Contains(r.Header.Get("User-Agent"), "Chrome/146.0.0.0") {
		t.Fatalf("User-Agent = %q, want Chrome-like header", r.Header.Get("User-Agent"))
	}
	if r.Header.Get("Referer") != "https://example.com/workgroup/?s%5Bq%5D=alex" {
		t.Fatalf("Referer = %q, want search referer", r.Header.Get("Referer"))
	}
	if r.Header.Get("Origin") != "https://example.com" {
		t.Fatalf("Origin = %q, want portal origin", r.Header.Get("Origin"))
	}
	if r.Header.Get("Accept") != "application/json, text/javascript, */*; q=0.01" {
		t.Fatalf("Accept = %q, want expected value", r.Header.Get("Accept"))
	}
	if r.Header.Get("X-Simple-Token") != "token" {
		t.Fatalf("X-Simple-Token = %q, want token", r.Header.Get("X-Simple-Token"))
	}
	if r.Header.Get("Cookie") != "s_company_id=27; cookie=value" {
		t.Fatalf("Cookie = %q, want original cookie with company id", r.Header.Get("Cookie"))
	}
}

func assertQueryParamAbsent(t *testing.T, r *http.Request, name string) {
	t.Helper()

	if _, ok := r.URL.Query()[name]; ok {
		t.Fatalf("Query = %s, want no %s parameter", r.URL.RawQuery, name)
	}
}

func testConfig() config.Config {
	return config.Config{
		UserID:      1000001,
		SimpleToken: "token",
		Cookie:      "s_company_id=27; cookie=value",
		BaseURL:     "https://example.com",
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func jsonResponse(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func htmlResponse(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Header:     http.Header{"Content-Type": []string{"text/html; charset=utf-8"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
