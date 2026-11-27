package portalapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/kontsevoye/achivator/internal/config"
	"github.com/kontsevoye/achivator/internal/parser"
)

var ErrSessionExpired = errors.New("session expired")

type AchievementsResponse struct {
	HTML   string `json:"html"`
	Status bool   `json:"status"`
	Title  string `json:"title"`
}

type SendResult struct {
	StatusCode int
	Status     bool
	Title      string
	RawBody    []byte
}

type Employee = parser.Employee

type Client struct {
	httpClient *http.Client
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = DefaultHTTPClient()
	}

	return &Client{
		httpClient: httpClient,
	}
}

func DefaultHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxConnsPerHost = 5
	transport.MaxIdleConnsPerHost = 5

	return &http.Client{Transport: transport}
}

func (c *Client) LoadAchievements(ctx context.Context, cfg config.Config) (AchievementsResponse, error) {
	endpoint, err := c.resolve(cfg, "/team/achievesAjax/dockPopup/")
	if err != nil {
		return AchievementsResponse{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return AchievementsResponse{}, fmt.Errorf("build achievements request: %w", err)
	}
	applySharedHeaders(request, cfg)
	query := request.URL.Query()
	query.Set("staff_id", strconv.Itoa(cfg.UserID))
	query.Set("_ajax", "1")
	if company, err := request.Cookie("s_company_id"); err == nil && company.Value != "" {
		query.Set("company_id", company.Value)
	}
	request.URL.RawQuery = query.Encode()

	response, err := c.httpClient.Do(request)
	if err != nil {
		return AchievementsResponse{}, fmt.Errorf("load achievements: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return AchievementsResponse{}, fmt.Errorf("read achievements response: %w", err)
	}

	var decoded AchievementsResponse
	if err := decodeJSONResponse(response, body, &decoded); err != nil {
		if errors.Is(err, ErrSessionExpired) {
			return AchievementsResponse{}, err
		}
		return AchievementsResponse{}, fmt.Errorf("decode achievements response: %w", err)
	}

	return decoded, nil
}

func (c *Client) SearchEmployees(ctx context.Context, cfg config.Config, searchQuery string) ([]Employee, error) {
	endpoint, err := c.resolve(cfg, "/workgroup/ajax/searchEmployees/")
	if err != nil {
		return nil, err
	}
	query := endpoint.Query()
	query.Set("search[q]", searchQuery)
	query.Set("_ajax", "1")
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build employee search request: %w", err)
	}
	applySharedHeaders(request, cfg)
	request.Header.Set("Referer", fmt.Sprintf("%s/workgroup/?s%%5Bq%%5D=%s", cfg.BaseURL, url.QueryEscape(searchQuery)))

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("search employees: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read employee search response: %w", err)
	}

	var decoded struct {
		Status bool   `json:"status"`
		HTML   string `json:"html"`
	}
	if err := decodeJSONResponse(response, body, &decoded); err != nil {
		if errors.Is(err, ErrSessionExpired) {
			return nil, err
		}
		return nil, fmt.Errorf("decode employee search response: %w", err)
	}
	if !decoded.Status {
		return nil, fmt.Errorf("employee search returned status=false")
	}

	employees, err := parser.ExtractEmployees(decoded.HTML)
	if err != nil {
		return nil, err
	}

	return employees, nil
}

func (c *Client) SendAchievement(ctx context.Context, cfg config.Config, achievementID int) (SendResult, error) {
	form := url.Values{}
	form.Set("comment", "")
	form.Set("staff_id", strconv.Itoa(cfg.UserID))
	form.Set("achieve_id", strconv.Itoa(achievementID))
	form.Set("_ajax", "1")

	endpoint, err := c.resolve(cfg, "/team/achievesAjax/dock/")
	if err != nil {
		return SendResult{}, err
	}
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint.String(),
		bytes.NewBufferString(form.Encode()),
	)
	if err != nil {
		return SendResult{}, fmt.Errorf("build send achievement request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	applySharedHeaders(request, cfg)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return SendResult{}, fmt.Errorf("send achievement #%d: %w", achievementID, err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return SendResult{}, fmt.Errorf("read send achievement #%d response: %w", achievementID, err)
	}

	var decoded struct {
		Status bool   `json:"status"`
		Title  string `json:"title"`
		Error  struct {
			Title string `json:"title"`
		} `json:"error"`
	}
	if err := decodeJSONResponse(response, body, &decoded); err != nil {
		if errors.Is(err, ErrSessionExpired) {
			return SendResult{}, err
		}
		return SendResult{}, fmt.Errorf("decode send achievement #%d response: %w", achievementID, err)
	}

	if decoded.Title == "" {
		decoded.Title = decoded.Error.Title
	}
	return SendResult{
		StatusCode: response.StatusCode,
		Status:     decoded.Status,
		Title:      decoded.Title,
		RawBody:    body,
	}, nil
}

func (c *Client) resolve(cfg config.Config, path string) (*url.URL, error) {
	parsedBaseURL, err := url.Parse(cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse baseURL: %w", err)
	}
	if parsedBaseURL.Scheme == "" || parsedBaseURL.Host == "" {
		return nil, fmt.Errorf("baseURL must include scheme and host")
	}

	endpoint := *parsedBaseURL
	endpoint.Path = path
	endpoint.RawPath = ""
	endpoint.RawQuery = ""
	endpoint.Fragment = ""

	return &endpoint, nil
}

func decodeJSONResponse(response *http.Response, body []byte, target any) error {
	switch response.StatusCode {
	case http.StatusUnauthorized:
		return fmt.Errorf("HTTP 401 Unauthorized: %w: refresh --cookie and --simpleToken", ErrSessionExpired)
	case http.StatusForbidden:
		return fmt.Errorf("HTTP 403 Forbidden: portal denied access")
	}
	if err := json.Unmarshal(body, target); err != nil {
		contentType := strings.ToLower(response.Header.Get("Content-Type"))
		if !json.Valid(body) && (strings.Contains(contentType, "text/html") || looksLikeHTML(body)) {
			if response.StatusCode == http.StatusOK {
				return fmt.Errorf("HTTP 200: portal returned HTML instead of JSON; if the session expired, refresh --cookie and --simpleToken")
			}
			return fmt.Errorf("HTTP %d: portal returned HTML instead of JSON", response.StatusCode)
		}
		return fmt.Errorf("HTTP %d: %w", response.StatusCode, err)
	}

	return nil
}

func looksLikeHTML(body []byte) bool {
	trimmed := bytes.TrimSpace(bytes.ToLower(body))
	return bytes.HasPrefix(trimmed, []byte("<!doctype")) || bytes.HasPrefix(trimmed, []byte("<html"))
}

func applySharedHeaders(request *http.Request, cfg config.Config) {
	request.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36")
	request.Header.Set("Referer", fmt.Sprintf("%s/workgroup/?employee=%d", cfg.BaseURL, cfg.UserID))
	request.Header.Set("Origin", cfg.BaseURL)
	request.Header.Set("Accept-Language", "ru,en;q=0.9,cy;q=0.8")
	request.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	request.Header.Set("X-Simple-Token", cfg.SimpleToken)
	request.Header.Set("Cookie", cfg.Cookie)
}
