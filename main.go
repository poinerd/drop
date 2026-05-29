package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"net/url"
)

func getListInFolder(filepath string) []string {
	var fileList []string

	list, _ := os.ReadDir(filepath)
	for _, file := range list {
		if !file.IsDir() {
			fileList = append(fileList, file.Name())
		}
	}
	return fileList
}

func getSharingFolder()string{
	var folder string

	if len(os.Args) > 1 {
		folder = os.Args[1] 
		return folder
	} else{
		folder = "./hack"
		return folder 
	}
}

func main() {

	folderToShare := getSharingFolder()
	fmt.Println(folderToShare)
	fmt.Printf("This is goDrop and you are sharing from %s", folderToShare)
    

	listener, _ := net.Listen("tcp", ":8080")

	for {
		conn, _ := listener.Accept()
		reader := bufio.NewReader(conn)

		// 1. READ THE VERY FIRST LINE FIRST (e.g., "GET /photo.jpg HTTP/1.1")
		firstLine, err := reader.ReadString('\n')
		if err != nil {
			conn.Close()
			continue
		}

		// 2. EXTRACT THE PATH FROM THE FIRST LINE
		parts := strings.Fields(firstLine)
		reqPath := "/"
		if len(parts) >= 2 {
			reqPath = parts[1] // This will be "/" or "/Colgate Paste" or "/favicon.ico"
		}

		// 3. FLUSH OUT THE REST OF THE HEADERS (Your original loop)
		for {
			readLine, err := reader.ReadString('\n')
			if err != nil || readLine == "\r\n" || readLine == "\n" || strings.TrimSpace(readLine) == "" {
				break
			}
		}

		// 4. THE ROUTING DECISION TREE

		// Handle the annoying browser icon request
		if reqPath == "/favicon.ico" {
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
			conn.Close()
			continue
		}

		// ROUTE A: User wants the homepage (Show the card layout with images)
		if reqPath == "/" {
			fileList := getListInFolder(folderToShare)

			// Added beautiful modern CSS cards that look great on a phone screen
			body := `<html>
<head>
    <title>goDrop</title>
	
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body { font-family: sans-serif; background: #f0f2f5; padding: 20px; text-align: center; }
        .grid { display: flex; flex-wrap: wrap; justify-content: center; gap: 20px; }
        .card { background: white; border-radius: 10px; box-shadow: 0 4px 8px rgba(0,0,0,0.1); width: 250px; padding: 15px; display: flex; flex-direction: column; align-items: center; }
        .card img { max-width: 100%; height: 150px; object-fit: cover; border-radius: 5px; background: #eee; }
        .file-name { margin: 10px 0; font-weight: bold; word-break: break-all; }
        .btn { background: #007bff; color: white; text-decoration: none; padding: 8px 16px; border-radius: 5px; font-weight: bold; width: 80%; }
    </style>
</head>
<body>
    <h1>goDrop Share</h1>
	<p>You are seeing content from folder: <strong>` + folderToShare + `</strong></p>
    <div class="grid">`

			if len(fileList) == 0 {
				body += "<p>This folder is empty or doesn't exist.</p>"
			} else {
				for _, fileName := range fileList {
					// We display the image on top, then the name, then the download button!
					body += fmt.Sprintf(`
        <div class="card">
            <img src="/%s" alt="preview">
            <div class="file-name">%s</div>
            <a class="btn" href="/%s">Download</a>
        </div>`, fileName, fileName, fileName)
				}
			}

			body += `</div></body></html>`

			status := "HTTP/1.1 200 OK\r\n"
			responseText := status +
				"Content-Type: text/html; charset=utf-8\r\n" +
				fmt.Sprintf("Content-Length: %d\r\n", len(body)) +
				"\r\n" +
				body

			conn.Write([]byte(responseText))
			conn.Close()

		} else {
			// ROUTE B: The browser is requesting an actual file (e.g., reqPath is "/Colgate Paste")
			// Remove the leading "/" to open the file locally
// 1. Import "net/url" at the top of your file if it isn't there!
// 2. Change your ROUTE B file line to this:
   
	escapedPath, _ := url.PathUnescape(reqPath)
	localFileName := strings.TrimPrefix(escapedPath, "/")			

	filePath := folderToShare + "/" + localFileName

			file, err := os.Open(filePath)
			if err != nil {
				// If the file can't be opened, send a 404
				conn.Write([]byte("HTTP/1.1 404 Not Found\r\nContent-Length: 9\r\n\r\nNot Found"))
				conn.Close()
				continue
			}

			fileInfo, _ := file.Stat()

			// Crucial download headers: application/octet-stream forces a real download file dialog
			fileHeader := "HTTP/1.1 200 OK\r\n" +
				"Content-Type: application/octet-stream\r\n" +
				fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n", localFileName) +
				fmt.Sprintf("Content-Length: %d\r\n", fileInfo.Size()) +
				"\r\n"

			// Send the HTTP headers first
			conn.Write([]byte(fileHeader))

			// Stream the raw bytes of the file directly into the TCP connection
			io.Copy(conn, file)
			file.Close()
			conn.Close()
		}
	}
}