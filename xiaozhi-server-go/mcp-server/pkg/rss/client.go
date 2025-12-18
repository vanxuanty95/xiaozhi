package rss

import (
	"fmt"
	"time"

	"github.com/mmcdole/gofeed"
)

// Client handles RSS feed operations
type Client struct {
	parser *gofeed.Parser
}

// NewClient creates a new RSS client
func NewClient() *Client {
	return &Client{
		parser: gofeed.NewParser(),
	}
}

// NewsArticle represents a news article from RSS feed
type NewsArticle struct {
	Title       string    `json:"title"`
	Link        string    `json:"link"`
	Description string    `json:"description"`
	Published   time.Time `json:"published"`
	Author      string    `json:"author"`
}

// FetchNews fetches news articles from an RSS feed URL
func (c *Client) FetchNews(rssURL string, limit int) ([]NewsArticle, error) {
	// Parse feed
	feed, err := c.parser.ParseURL(rssURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse RSS feed: %w", err)
	}

	// Convert to articles
	var articles []NewsArticle
	count := 0
	for _, item := range feed.Items {
		if count >= limit {
			break
		}

		article := NewsArticle{
			Title: item.Title,
			//Link:        item.Link,
			//Description: item.Description,
		}

		if item.PublishedParsed != nil {
			article.Published = *item.PublishedParsed
		} else if item.UpdatedParsed != nil {
			article.Published = *item.UpdatedParsed
		}

		if item.Author != nil {
			article.Author = item.Author.Name
		}

		articles = append(articles, article)
		count++
	}

	return articles, nil
}
