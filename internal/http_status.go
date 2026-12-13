package internal

type HttpStatusLine struct {
	ProtocolVersion *string
	Code            int
	Text            string
}

var (
	OK       = HttpStatusLine{Code: 200, Text: "OK"}
	NotFound = HttpStatusLine{Code: 404, Text: "Not Found"}
)
