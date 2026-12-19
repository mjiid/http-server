package response

type HttpResponse struct {
	StatusLine HttpResponseStatusLine
	Headers    map[string]any
	Body       []byte
}

type HttpResponseStatusLine struct {
	ProtocolVersion string
	Code            int
	Text            string
}
