package response

import (
	"github.com/mjiid/http-server/internal"
	"github.com/mjiid/http-server/internal/request"
	"github.com/mjiid/http-server/internal/status"
)

func CreateHttpResponse(httpRequest request.HttpRequest) HttpResponse {

	headers := make(map[string]any)

	headers["Content-Type"] = "text/plain"
	headers["Content-Length"] = len(httpRequest.Body)
	headers["Connection"] = "keep-alive"
	headers["Cache-Control"] = "no-store"
	headers["Server"] = internal.Server

	httpResponse := HttpResponse{
		StatusLine: HttpResponseStatusLine{ProtocolVersion: internal.ProtocolVersion, Code: status.HTTP_200_OK, Text: status.StatusText(status.HTTP_200_OK)},
		Headers:    headers,
		Body:       httpRequest.Body,
	}

	return httpResponse
}
