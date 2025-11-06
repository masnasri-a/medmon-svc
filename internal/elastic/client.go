package elastic

import (
	"context"
	"crypto/tls"
	"net/http"

	elasticsearch "github.com/elastic/go-elasticsearch/v8"
	"github.com/nasriadzlani/medmon-be-svc/config"
)

type Client struct {
	es          *elasticsearch.Client
	indexPrefix string
}

func NewClient(cfg *config.Config) (*Client, error) {
	esCfg := elasticsearch.Config{
		Addresses: cfg.Elasticsearch.Addresses,
		Username:  cfg.Elasticsearch.Username,
		Password:  cfg.Elasticsearch.Password,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // For development only
			},
		},
	}

	es, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		return nil, err
	}

	// Test connection
	_, err = es.Info()
	if err != nil {
		return nil, err
	}

	return &Client{
		es:          es,
		indexPrefix: cfg.Elasticsearch.IndexPrefix,
	}, nil
}

func (c *Client) GetES() *elasticsearch.Client {
	return c.es
}

func (c *Client) GetIndexPrefix() string {
	return c.indexPrefix
}

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.es.Info()
	return err
}
