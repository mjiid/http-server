package internal

type HttpRequest struct {
	RequestLine HttpRequestLine
	Headers     map[string]string
	Body        *string
}
