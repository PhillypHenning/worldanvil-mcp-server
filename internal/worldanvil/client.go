package worldanvil

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/yourusername/worldanvil-mcp-server/internal/config"
)

// Client handles communication with the World Anvil API
type Client struct {
	config     *config.Config
	httpClient *http.Client
}

// Article represents a World Anvil article
type Article struct {
	ID       string                 `json:"id"`
	Title    string                 `json:"title"`
	URL      string                 `json:"url,omitempty"`
	Category string                 `json:"category,omitempty"`
	Content  string                 `json:"content,omitempty"`
	Excerpt  string                 `json:"excerpt,omitempty"`
	Tags     []string               `json:"tags,omitempty"`
	Meta     map[string]interface{} `json:"meta,omitempty"`
}

// SearchResponse represents the API search response
type SearchResponse struct {
	Articles []Article `json:"articles"`
}

// NewClient creates a new World Anvil API client
func NewClient(cfg *config.Config) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// buildRequest creates an HTTP request with proper headers
func (c *Client) buildRequest(ctx context.Context, method, endpoint string) (*http.Request, error) {
	fullURL := c.config.APIURL + endpoint
	
	req, err := http.NewRequestWithContext(ctx, method, fullURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-auth-token", c.config.APIKey)
	req.Header.Set("x-application-key", c.config.ApplicationKey)
	req.Header.Set("User-Agent", "WorldAnvilMCPServer/1.0.0")

	return req, nil
}

// doRequest executes an HTTP request and handles the response
func (c *Client) doRequest(req *http.Request, result interface{}) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// SearchArticles searches for articles by query
func (c *Client) SearchArticles(ctx context.Context, query string, limit int) ([]Article, error) {
	endpoint := fmt.Sprintf("/world/%s/search", c.config.WorldID)
	
	req, err := c.buildRequest(ctx, http.MethodGet, endpoint)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Set("term", query)
	q.Set("limit", fmt.Sprintf("%d", limit))
	req.URL.RawQuery = q.Encode()

	var response SearchResponse
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return response.Articles, nil
}

// GetArticle retrieves a specific article by ID
func (c *Client) GetArticle(ctx context.Context, articleID string) (*Article, error) {
	endpoint := fmt.Sprintf("/world/%s/article/%s", c.config.WorldID, url.PathEscape(articleID))
	
	req, err := c.buildRequest(ctx, http.MethodGet, endpoint)
	if err != nil {
		return nil, err
	}

	var article Article
	if err := c.doRequest(req, &article); err != nil {
		return nil, err
	}

	return &article, nil
}

// ListArticlesByCategory lists articles filtered by category
func (c *Client) ListArticlesByCategory(ctx context.Context, category string, limit int) ([]Article, error) {
	endpoint := fmt.Sprintf("/world/%s/articles", c.config.WorldID)
	
	req, err := c.buildRequest(ctx, http.MethodGet, endpoint)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Set("category", category)
	q.Set("limit", fmt.Sprintf("%d", limit))
	req.URL.RawQuery = q.Encode()

	var response struct {
		Articles []Article `json:"articles"`
	}
	if err := c.doRequest(req, &response); err != nil {
		return nil, err
	}

	return response.Articles, nil
}

// GetArticleDetails retrieves full article details including content
func (c *Client) GetArticleDetails(ctx context.Context, articleID string) (*Article, error) {
	// For detailed view, we might want granularity parameter
	endpoint := fmt.Sprintf("/world/%s/article/%s", c.config.WorldID, url.PathEscape(articleID))
	
	req, err := c.buildRequest(ctx, http.MethodGet, endpoint)
	if err != nil {
		return nil, err
	}

	// Add granularity for full details
	q := req.URL.Query()
	q.Set("granularity", "1")
	req.URL.RawQuery = q.Encode()

	var article Article
	if err := c.doRequest(req, &article); err != nil {
		return nil, err
	}

	return &article, nil
}
