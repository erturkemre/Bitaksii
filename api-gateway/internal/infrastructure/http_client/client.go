package http_client

import (
	"net/http"
	"time"
)

type HTTPClient struct {
	client *http.Client
}

func NewHTTPClient() *HTTPClient {
	return &HTTPClient{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *HTTPClient) Do(req *http.Request) (*http.Response, error) {
	return c.client.Do(req)
}

func (c *HTTPClient) Get(url string) (*http.Response, error) {
	return c.client.Get(url)
}

func (c *HTTPClient) Post(url string, contentType string, body interface{}) (*http.Response, error) {
	return c.client.Post(url, contentType, nil)
}
