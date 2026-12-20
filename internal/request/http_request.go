package request

import (
	"bufio"
	"io"
	"log"
	"strconv"
	"strings"

	"github.com/mjiid/http-server/internal/method"
)

func ParseRequest(requestContent [][]byte, bufReader *bufio.Reader) HttpRequest {
	requestLine := strings.Split(string(requestContent[0]), " ")
	reqMethod := requestLine[0]
	path := requestLine[1]
	protocolVersion := requestLine[2]

	requestHeaders := make(map[string]any)
	var requestBody []byte

	for _, line := range requestContent[1:] {
		record, value, _ := strings.Cut(string(line), ":")
		requestHeaders[record] = strings.Trim(value, " ")
	}

	if contentLength, ok := requestHeaders["Content-Length"].(string); ok {
		n, err := strconv.Atoi(strings.TrimSpace(contentLength))
		if err != nil {
			log.Println("Content length is not a number")
		} else {
			requestBody = make([]byte, n)
			_, err := io.ReadFull(bufReader, requestBody)

			if err != nil {
				log.Print("Couldn't read the body")
			}

		}

	}

	httpRequest := HttpRequest{
		RequestLine: HttpRequestLine{Method: (method.HttpMethod)(reqMethod), Path: path, ProtocolVersion: protocolVersion},
		Headers:     requestHeaders,
		Body:        requestBody,
	}

	return httpRequest
}
