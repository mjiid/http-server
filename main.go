package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/mjiid/http-server/internal"
)

var HTTP_VERSION string = "HTTP/1.1"

func parseContent(requestContent []byte, conn net.Conn) {
	writer := bufio.NewWriter(conn)
	response := "hello, world!"
	httpResponse := internal.HttpResponse{
		StatusLine:    internal.OK,
		Date:          time.Now(),
		Server:        conn.LocalAddr().String(),
		ContentType:   "text/plain",
		ContentLength: len(response),
		CacheControl:  "no-cache",
		Connection:    "keep-alive",
	}

	headers := make(map[string]any)

	headers["Content-Type"] = httpResponse.ContentType
	headers["Content-Length"] = httpResponse.ContentLength
	headers["Connection"] = httpResponse.Connection
	headers["Cache-Control"] = httpResponse.CacheControl

	fmt.Fprintf(writer, "%s %d %s\r\n", HTTP_VERSION, httpResponse.StatusLine.Code, httpResponse.StatusLine.Text)

	for k, v := range headers {
		fmt.Fprintf(writer, "%s: %v\r\n", k, v)
	}
	writer.Write([]byte("\r\n"))

	writer.Write([]byte(response))

	writer.Flush()

}

func handleConnection(conn net.Conn) {
	fmt.Println("Handling new connection...")

	defer func() {
		fmt.Println("Closing connection...")
		conn.Close()
	}()

	timeoutDuration := 1 * time.Minute
	bufReader := bufio.NewReader(conn)
	var requestContent []byte

	for {
		conn.SetReadDeadline(time.Now().Add(timeoutDuration))

		bytes, err := bufReader.ReadBytes('\n')
		if err != nil {
			log.Print(err)
			return
		}

		if string(bytes) == "\r\n" {
			break
		}

		requestContent = append(requestContent, bytes...)
	}

	parseContent(requestContent, conn)

}

func main() {
	fmt.Println("Creating the http server...")
	ln, err := net.Listen("tcp", ":80")
	if err != nil {
		log.Print("Error starting the http server...")
		return
	}

	defer func() {
		ln.Close()
		fmt.Println("Closing Listener...")
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Print("Error establishing connecetion...")
			break
		}
		go handleConnection(conn)
	}
}
