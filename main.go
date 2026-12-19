package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/mjiid/http-server/internal"
	"github.com/mjiid/http-server/internal/request"
	"github.com/mjiid/http-server/internal/response"
)

func parseContent(requestContent [][]byte, conn net.Conn, bufReader *bufio.Reader) {
	writer := bufio.NewWriter(conn)

	httpRequest := request.ParseRequest(requestContent, bufReader)

	httpResponse := response.CreateHttpResponse(httpRequest)

	fmt.Fprintf(writer, "%s %d %s\r\n", internal.ProtocolVersion, httpResponse.StatusLine.Code, httpResponse.StatusLine.Text)

	for k, v := range httpResponse.Headers {
		fmt.Fprintf(writer, "%s: %v\r\n", k, v)
	}
	writer.Write([]byte("\r\n"))

	writer.Write([]byte(httpResponse.Body))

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
	var requestContent [][]byte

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

		requestContent = append(requestContent, bytes)
	}

	parseContent(requestContent, conn, bufReader)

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
