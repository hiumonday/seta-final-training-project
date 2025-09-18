package elasticsearch

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"log"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/typedapi/core/search"
	"github.com/elastic/go-elasticsearch/v9/typedapi/types"
)

type TypedClient struct {
	client *elasticsearch.TypedClient
}

type PostDocument struct {
	ID      int      `json:"id"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type SearchResponse struct {
	Hits struct {
		Total struct {
			Value int `json:"value"`
		} `json:"total"`
		Hits []struct {
			Source PostDocument `json:"_source"`
			Score  float64      `json:"_score"`
		} `json:"hits"`
	} `json:"hits"`
}

type RelatedSearchRequest struct {
	Query struct {
		Bool struct {
			MustNot []struct {
				Term struct {
					ID int `json:"id"`
				} `json:"term"`
			} `json:"must_not"`
			Should []struct {
				Terms struct {
					Tags []string `json:"tags"`
				} `json:"terms"`
			} `json:"should"`
		} `json:"bool"`
	} `json:"query"`
	Size int `json:"size"`
}

func NewClient() *TypedClient {

	client, err := elasticsearch.NewTypedClient(elasticsearch.Config{
		// Username: os.Getenv("ELASTICSEARCH_USERNAME"),
		// Password: os.Getenv("ELASTICSEARCH_PASSWORD"),
		CloudID: os.Getenv("ELASTIC_CloudID"),
		APIKey:  os.Getenv("ELASTIC_ApiKey"),
	})
	if err != nil {
		log.Printf("Failed to create Elasticsearch client: %v", err)
	}
	log.Printf("Elasticsearch client created: %+v", client)

	return &TypedClient{
		client: client,
	}
}

// IndexPost indexes a post document in Elasticsearch
func (c *TypedClient) IndexPost(post *PostDocument) error {
	_, err := c.client.Index("posts").
		Id(strconv.Itoa(post.ID)).
		Request(post).
		Do(context.TODO())

	if err != nil {
		log.Printf("Failed to index post %d: %v", post.ID, err)
		return fmt.Errorf("failed to index post: %w", err)
	}

	return nil
}

// SearchPosts searches for posts using multi-match query
func (c *TypedClient) SearchPosts(ctx context.Context, query string) ([]PostDocument, error) {
	searchResp, err := c.client.Search().
		Index("posts").
		Request(&search.Request{
			Query: &types.Query{
				MultiMatch: &types.MultiMatchQuery{
					Query:  query,
					Fields: []string{"title", "content"},
				},
			},
		}).Do(context.Background())

	if err != nil {
		return nil, fmt.Errorf("search error: %w", err)
	}

	posts := make([]PostDocument, 0)
	for _, hit := range searchResp.Hits.Hits {
		var post PostDocument
		if err := json.Unmarshal(hit.Source_, &post); err != nil {
			continue
		}
		posts = append(posts, post)
	}

	return posts, nil
}

// SearchRelatedPosts finds posts with similar tags
func (c *TypedClient) SearchRelatedPosts(ctx context.Context, tags []string, excludeID int, limit int) ([]PostDocument, error) {
	// Build the bool query
	query := &types.Query{
		Bool: &types.BoolQuery{
			Should: make([]types.Query, 0),
			MustNot: []types.Query{
				{
					Term: map[string]types.TermQuery{
						"id": {Value: excludeID},
					},
				},
			},
		},
	}

	// Add should clauses for each tag
	for _, tag := range tags {
		shouldQuery := types.Query{
			Term: map[string]types.TermQuery{
				"tags": {Value: tag},
			},
		}
		query.Bool.Should = append(query.Bool.Should, shouldQuery)
	}

	// Execute search
	searchResp, err := c.client.Search().
		Index("posts").
		Request(&search.Request{
			Query: query,
			Size:  &limit,
		}).Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("related posts search error: %w", err)
	}

	// Parse results
	posts := make([]PostDocument, 0)
	for _, hit := range searchResp.Hits.Hits {
		var post PostDocument
		if err := json.Unmarshal(hit.Source_, &post); err != nil {
			log.Printf("Failed to unmarshal post: %v", err)
			continue
		}
		posts = append(posts, post)
	}

	return posts, nil
}

// CreateIndex creates the posts index with proper mapping
func (c *TypedClient) CreateIndex() {
	c.client.Indices.Create("search-post1").Do(context.TODO())
}
