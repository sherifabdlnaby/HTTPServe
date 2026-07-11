package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"time"
)

func main() {
	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("Accepted a connection...")

		go ServeConn(conn)
	}
}

func ServeConn(conn net.Conn) {
	// Close Connection after Serve
	defer func() { _ = conn.Close() }()

	// Deadline TIMEOUT
	if err := conn.SetDeadline(time.Now().Add(time.Second * 30)); err != nil {
		log.Println(err)
		return
	}

	// Create Buffer and Read
	scanner := bufio.NewScanner(conn)

	// Parse Header
	headers := parseHeader(scanner)

	// Respond
	responseBody := "HELLO WORLD <br/> You requested: " + headers["uri"]
	if err := writeResponse(conn, responseBody); err != nil {
		log.Println(err)
	}
}

func writeResponse(conn net.Conn, responseBody string) error {
	if _, err := io.WriteString(conn, "HTTP/1.1 200 OK\r\n"); err != nil {
		return err
	}
	if _, err := io.WriteString(conn, "content-type: text/html; charset=UTF-8\r\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(conn, "Content-Length: %d\r\n", len(responseBody)); err != nil {
		return err
	}
	if _, err := io.WriteString(conn, "\r\n"); err != nil {
		return err
	}
	_, err := io.WriteString(conn, responseBody)
	return err
}

func parseHeader(scanner *bufio.Scanner) map[string]string {
	// parse
	headers := make(map[string]string)
	// Scan Request-Line
	if scanner.Scan() {
		headers["request-line"] = scanner.Text()
		requestLineFields := strings.Fields(scanner.Text())
		headers["method"] = requestLineFields[0]
		headers["uri"] = requestLineFields[1]
		headers["http-version"] = requestLineFields[2]
	}
	for scanner.Scan() {
		line := scanner.Text()

		keyIndex := strings.IndexRune(line, ':')
		if keyIndex == -1 {
			break // TODO Invalid Headers error
		}

		headers[line[:keyIndex]] = line[keyIndex+2:]
	}
	return headers
}
