package v8

import "net/http"

// TODO (MK)

type ProxmoxClient struct {
	BaseUrl    string
	UserName   string
	APIKey     string
	httpClient *http.Client
}

func CreateNewProxmoxClient() *ProxmoxClient {

	panic("You are using the wrong version! V8 is currently not avaliable!")

	// return &ProxmoxClient{}
}
