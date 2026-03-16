package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"shelfer-pos/internal/domain"
	"shelfer-pos/internal/repository"
)

type Client struct {
	sessRepo *repository.SessionRepo
	http     *http.Client
}

func NewClient(sessRepo *repository.SessionRepo) *Client {
	return &Client{sessRepo: sessRepo, http: &http.Client{Timeout: 30 * time.Second}}
}

func (c *Client) baseURL() string {
	return c.sessRepo.GetConfig("backend_url")
}

// AuthedGet makes an authenticated GET. Refreshes token on 401.
func (c *Client) AuthedGet(url string) ([]byte, int, error) {
	return c.authedRequest("GET", url, nil)
}

// AuthedPost makes an authenticated POST. Refreshes token on 401.
func (c *Client) AuthedPost(url string, body []byte) ([]byte, int, error) {
	return c.authedRequest("POST", url, body)
}

func (c *Client) authedRequest(method, url string, body []byte) ([]byte, int, error) {
	sess, err := c.sessRepo.Get()
	if err != nil || sess == nil {
		return nil, 0, fmt.Errorf("no session")
	}

	respBody, status, err := c.doRequest(method, url, body, sess.AccessToken)
	if err != nil {
		return nil, 0, err
	}

	if status == 401 {
		newSess, refreshErr := c.RefreshToken(sess.RefreshToken)
		if refreshErr != nil {
			c.sessRepo.SetConfig("auth_valid", "false")
			return nil, 401, fmt.Errorf("auth expired")
		}
		sess.AccessToken = newSess.AccessToken
		sess.RefreshToken = newSess.RefreshToken
		c.sessRepo.Save(sess)
		c.sessRepo.SetConfig("auth_valid", "true")
		return c.doRequest(method, url, body, newSess.AccessToken)
	}

	return respBody, status, nil
}

func (c *Client) doRequest(method, url string, body []byte, token string) ([]byte, int, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	return respBody, resp.StatusCode, nil
}

func (c *Client) Login(backendURL, email, password string) (*domain.Session, error) {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	resp, err := c.http.Post(backendURL+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("login request: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		var errResp struct{ Error struct{ Message string } }
		json.Unmarshal(respBody, &errResp)
		msg := errResp.Error.Message
		if msg == "" {
			msg = "login failed"
		}
		return nil, fmt.Errorf("%s", msg)
	}

	var result struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	json.Unmarshal(respBody, &result)

	payload := decodeJWT(result.Data.AccessToken)
	if payload == nil {
		return nil, fmt.Errorf("invalid token")
	}

	return &domain.Session{
		UserID:       getString(payload, "sub"),
		UserRole:     getString(payload, "role"),
		TenantID:     getString(payload, "tenant_id"),
		AccessToken:  result.Data.AccessToken,
		RefreshToken: result.Data.RefreshToken,
	}, nil
}

func (c *Client) RefreshToken(refreshToken string) (*domain.Session, error) {
	body, _ := json.Marshal(map[string]string{"refresh_token": refreshToken})
	resp, err := c.http.Post(c.baseURL()+"/api/v1/auth/refresh", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("refresh request: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("refresh failed (HTTP %d)", resp.StatusCode)
	}

	var result struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	json.Unmarshal(respBody, &result)

	return &domain.Session{
		AccessToken:  result.Data.AccessToken,
		RefreshToken: result.Data.RefreshToken,
	}, nil
}

func (c *Client) RegisterDevice(branchID, deviceCode, appVersion string) (deviceID string, err error) {
	body, _ := json.Marshal(map[string]string{
		"branch_id":   branchID,
		"device_code": deviceCode,
		"app_version": appVersion,
	})
	respBody, status, err := c.authedRequest("POST", c.baseURL()+"/api/v1/devices/register", body)
	if err != nil {
		return "", err
	}
	if status >= 400 {
		var errResp struct{ Error struct{ Message string } }
		json.Unmarshal(respBody, &errResp)
		return "", fmt.Errorf("device registration: %s", errResp.Error.Message)
	}
	var result struct {
		Data struct{ ID string `json:"id"` } `json:"data"`
	}
	json.Unmarshal(respBody, &result)
	return result.Data.ID, nil
}

func (c *Client) FetchProducts() ([]domain.Product, error) {
	respBody, status, err := c.authedRequest("GET", c.baseURL()+"/api/v1/products?per_page=5000", nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("products fetch failed (HTTP %d)", status)
	}
	var result struct {
		Data []domain.Product `json:"data"`
	}
	json.Unmarshal(respBody, &result)
	return result.Data, nil
}

func (c *Client) FetchBranches(token string) ([]domain.BranchInfo, error) {
	url := c.baseURL() + "/api/v1/branches?per_page=50"
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Data []domain.BranchInfo `json:"data"`
	}
	json.Unmarshal(body, &result)
	return result.Data, nil
}

func (c *Client) FetchInventory(branchID string) ([]domain.StockLevel, error) {
	respBody, status, err := c.authedRequest("GET", c.baseURL()+"/api/v1/inventory?branch_id="+branchID+"&per_page=5000", nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("inventory fetch failed (HTTP %d)", status)
	}
	var result struct {
		Data []struct {
			ProductID      string `json:"product_id"`
			QuantityOnHand int    `json:"quantity_on_hand"`
		} `json:"data"`
	}
	json.Unmarshal(respBody, &result)
	var levels []domain.StockLevel
	for _, r := range result.Data {
		levels = append(levels, domain.StockLevel{ProductID: r.ProductID, QuantityOnHand: r.QuantityOnHand})
	}
	return levels, nil
}

func (c *Client) FetchUserName(token, userID string) string {
	url := c.baseURL() + "/api/v1/users/" + userID
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.http.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Data struct{ Name string `json:"name"` } `json:"data"`
	}
	json.Unmarshal(body, &result)
	return result.Data.Name
}

func (c *Client) CheckOnline() bool {
	resp, err := c.http.Get(c.baseURL() + "/health")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == 200
}

func decodeJWT(token string) map[string]any {
	parts := bytes.Split([]byte(token), []byte("."))
	if len(parts) < 2 {
		return nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(string(parts[1]))
	if err != nil {
		return nil
	}
	var result map[string]any
	json.Unmarshal(decoded, &result)
	return result
}

func getString(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
