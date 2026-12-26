package internal

import(
	"net/http"
)

func InternalHttpClient() *http.Client{
	client := &http.Client{}
	return client
}