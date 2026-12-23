package v7

import "net/http"

// TODO (MK)

type ProxmoxClient struct {
	BaseUrl    string
	UserName   string
	apiKey     string
	httpClient *http.Client
}

func CreateNewProxmoxClient() *ProxmoxClient {

	panic("You are using the wrong version! V7 is currently not avaliable!")

	// return &ProxmoxClient{}
}
