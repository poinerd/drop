package main

import (
	"bufio"
	"bytes" 
	"fmt"
	"html/template" 
	"io"
	"net"
	"net/url"
	"os"
	"strings"
)

func main() {
	folderToShare := getSharingFolder()
	fmt.Println(folderToShare)
	fmt.Printf("This is goDrop and you are sharing from %s\n", folderToShare)

	listener, _ := net.Listen("tcp", ":8080")

	for {
		conn, _ := listener.Accept()
		reader := bufio.NewReader(conn)

		// 1. READ THE VERY FIRST LINE FIRST
		firstLine, err := reader.ReadString('\n')
		if err != nil {
			conn.Close()
			continue
		}

		// 2. EXTRACT THE PATH FROM THE FIRST LINE
		parts := strings.Fields(firstLine)
		reqPath := "/"
		if len(parts) >= 2 {
			reqPath = parts[1]
		}

		// 3. FLUSH OUT THE REST OF THE HEADERS
		for {
			readLine, err := reader.ReadString('\n')
			if err != nil || readLine == "\r\n" || readLine == "\n" || strings.TrimSpace(readLine) == "" {
				break
			}
		}

		// 4. THE ROUTING DECISION TREE
		if reqPath == "/favicon.ico" {
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
			conn.Close()
			continue
		}

		// ROUTE A: User wants the homepage (Parsing external file)
		if reqPath == "/" {
			fileList := getListInFolder(folderToShare)

			// A. Parse your external HTML file
			tmpl, err := template.ParseFiles("web/index.html")
			if err != nil {
				fmt.Println("Error loading HTML template:", err)
				conn.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n\r\nError loading UI."))
				conn.Close()
				continue
			}

			// B. Prepare the data to map into your placeholders
			templateData := struct {
				Folder string
				Files  []string
			}{
				Folder: folderToShare,
				Files:  fileList,
			}

			// C. Execute the template into an in-memory buffer to check its final size
			var buf bytes.Buffer
			err = tmpl.Execute(&buf, templateData)
			if err != nil {
				fmt.Println("Error compiling template data:", err)
				conn.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n\r\n"))
				conn.Close()
				continue
			}

			// D. Construct and write the HTTP headers using the buffer length
			status := "HTTP/1.1 200 OK\r\n"
			headers := status +
				"Content-Type: text/html; charset=utf-8\r\n" +
				fmt.Sprintf("Content-Length: %d\r\n", buf.Len()) +
				"\r\n"

			conn.Write([]byte(headers))

			// E. Pump the compiled template HTML body directly out to the TCP connection socket
			buf.WriteTo(conn)
			conn.Close()

		} else {
			// ROUTE B: The browser is requesting an actual file
			escapedPath, _ := url.PathUnescape(reqPath)
			localFileName := strings.TrimPrefix(escapedPath, "/")

			filePath := folderToShare + "/" + localFileName

			file, err := os.Open(filePath)
			if err != nil {
				conn.Write([]byte("HTTP/1.1 404 Not Found\r\nContent-Length: 9\r\n\r\nNot Found"))
				conn.Close()
				continue
			}

			fileInfo, _ := file.Stat()

			fileHeader := "HTTP/1.1 200 OK\r\n" +
				"Content-Type: application/octet-stream\r\n" +
				fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n", localFileName) +
				fmt.Sprintf("Content-Length: %d\r\n", fileInfo.Size()) +
				"\r\n"

			conn.Write([]byte(fileHeader))

			io.Copy(conn, file)
			file.Close()
			conn.Close()
		}
	}
}