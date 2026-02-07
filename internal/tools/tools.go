package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yourusername/worldanvil-mcp-server/internal/config"
	"github.com/yourusername/worldanvil-mcp-server/internal/worldanvil"
)

// RegisterTools registers all World Anvil MCP tools
func RegisterTools(server *mcp.Server, cfg *config.Config) {
	client := worldanvil.NewClient(cfg)

	// Register search_articles tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_articles",
		Description: "Search for articles by title or content in your World Anvil world",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args SearchArticlesArgs) (*mcp.CallToolResult, interface{}, error) {
		return searchArticles(ctx, client, args)
	})

	// Register get_article tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_article",
		Description: "Retrieve a specific article by its unique identifier",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetArticleArgs) (*mcp.CallToolResult, interface{}, error) {
		return getArticle(ctx, client, args)
	})

	// Register list_articles_by_category tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_articles_by_category",
		Description: "List articles filtered by category (creature, location, npc, item, etc.)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListByCategoryArgs) (*mcp.CallToolResult, interface{}, error) {
		return listArticlesByCategory(ctx, client, args)
	})

	// Register get_article_details tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_article_details",
		Description: "Get complete article details including full content and metadata",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetArticleArgs) (*mcp.CallToolResult, interface{}, error) {
		return getArticleDetails(ctx, client, args)
	})
}

// SearchArticlesArgs defines the arguments for search_articles
type SearchArticlesArgs struct {
	Query string `json:"query" jsonschema:"required" jsonschema_description:"Search term to look for in article titles and content"`
	Limit int    `json:"limit,omitempty" jsonschema_description:"Maximum number of results to return (default: 10)"`
}

// GetArticleArgs defines the arguments for get_article
type GetArticleArgs struct {
	ID string `json:"id" jsonschema:"required" jsonschema_description:"The unique identifier of the article"`
}

// ListByCategoryArgs defines the arguments for list_articles_by_category
type ListByCategoryArgs struct {
	Category string `json:"category" jsonschema:"required" jsonschema_description:"Category name (e.g., creature, location, npc, item)"`
	Limit    int    `json:"limit,omitempty" jsonschema_description:"Maximum number of results to return (default: 20)"`
}

func searchArticles(ctx context.Context, client *worldanvil.Client, args SearchArticlesArgs) (*mcp.CallToolResult, interface{}, error) {
	limit := args.Limit
	if limit == 0 {
		limit = 10
	}

	articles, err := client.SearchArticles(ctx, args.Query, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to search articles: %w", err)
	}

	// Format results as JSON
	data, err := json.MarshalIndent(articles, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to format results: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Found %d article(s) matching '%s':\n\n%s", len(articles), args.Query, string(data)),
			},
		},
	}, articles, nil
}

func getArticle(ctx context.Context, client *worldanvil.Client, args GetArticleArgs) (*mcp.CallToolResult, interface{}, error) {
	article, err := client.GetArticle(ctx, args.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get article: %w", err)
	}

	data, err := json.MarshalIndent(article, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to format article: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Article: %s\n\n%s", article.Title, string(data)),
			},
		},
	}, article, nil
}

func listArticlesByCategory(ctx context.Context, client *worldanvil.Client, args ListByCategoryArgs) (*mcp.CallToolResult, interface{}, error) {
	limit := args.Limit
	if limit == 0 {
		limit = 20
	}

	articles, err := client.ListArticlesByCategory(ctx, args.Category, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list articles: %w", err)
	}

	data, err := json.MarshalIndent(articles, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to format results: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Found %d article(s) in category '%s':\n\n%s", len(articles), args.Category, string(data)),
			},
		},
	}, articles, nil
}

func getArticleDetails(ctx context.Context, client *worldanvil.Client, args GetArticleArgs) (*mcp.CallToolResult, interface{}, error) {
	article, err := client.GetArticleDetails(ctx, args.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get article details: %w", err)
	}

	data, err := json.MarshalIndent(article, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to format article: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Article Details: %s\n\n%s", article.Title, string(data)),
			},
		},
	}, article, nil
}
