package internal

type HttpMethod string

var (
	Get    HttpMethod = "GET"
	Post   HttpMethod = "POST"
	Put    HttpMethod = "PUT"
	Delete HttpMethod = "DELETE"
	Patch  HttpMethod = "PATCH"
)

type HttpRequestLine struct {
	Method          *HttpMethod
	Path            *string
	ProtocolVersion *string
}

var (
	GET    = HttpRequestLine{Method: &Get}
	POST   = HttpRequestLine{Method: &Post}
	PUT    = HttpRequestLine{Method: &Put}
	DELETE = HttpRequestLine{Method: &Delete}
	PATCH  = HttpRequestLine{Method: &Patch}
)
