package v7

import "net/http"

type ProxmoxClient struct {
	BaseUrl    string
	UserName   string
	apiKey     string
	httpClient *http.Client
}

func CreateNewProxmoxClient(url, name, apiKey string, client *http.Client) *ProxmoxClient {
	return &ProxmoxClient{
		BaseUrl:    url,
		UserName:   name,
		apiKey:     apiKey,
		httpClient: client,
	}
}
