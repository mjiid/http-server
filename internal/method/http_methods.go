package method

type HttpMethod string

var (
	Get    HttpMethod = "GET"
	Post   HttpMethod = "POST"
	Put    HttpMethod = "PUT"
	Delete HttpMethod = "DELETE"
	Patch  HttpMethod = "PATCH"
)
