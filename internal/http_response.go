package internal

import "time"

type HttpResponse struct {
	StatusLine    HttpStatusLine
	Date          time.Time
	Server        string
	ContentType   string
	ContentLength int
	CacheControl  string
	Connection    string
}
