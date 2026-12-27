package v6

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/Mikel-217/smafo/internal/provider/proxmox/v6/structs"
)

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

var (
	request *http.Request
	err     error
)

func (p *ProxmoxClient) ExecuteRequest[T any](ctx context.Context, requestedPath, method, jsonBody string) ([]T, error) {

	if jsonBody == "" {
		request, err = http.NewRequestWithContext(ctx, method, p.BaseUrl+requestedPath, nil)
	} else {
		request, err = http.NewRequestWithContext(ctx, method, p.BaseUrl+requestedPath, bytes.NewReader([]byte(jsonBody)))
	}

	if err != nil {
		return nil, err
	}

	if val := request.Header.Get("Authorization"); val == "" {
		request.Header.Add("Authorization", "PVEAPIToken="+p.apiKey)
	}

	// TODO (MK): Add retry logik here!
	// -> for now, we just use this without retrying. Just so we can test this shitty code...

	response, err := p.httpClient.Do(request)

	if err != nil {
		return nil, err
	}

	content, err := io.ReadAll(response.Body)

	if err != nil {
		return nil, err
	}

	wrapperItem := structs.ProxmoxWrapper[T]{}

	if err := json.Unmarshal(content, &wrapperItem); err != nil {
		return nil, err
	}

	return wrapperItem.EndWrapper(), nil
}
