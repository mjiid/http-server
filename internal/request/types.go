package request

import "github.com/mjiid/http-server/internal/method"

type HttpRequest struct {
	RequestLine HttpRequestLine
	Headers     map[string]any
	Body        []byte
}

type HttpRequestLine struct {
	Method          method.HttpMethod
	Path            string
	ProtocolVersion string
}
