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
	"path/filepath"
	"strings"
)

func main() {
	folderToShare := getSharingFolder()
	fmt.Println(folderToShare)

	fmt.Printf("This is goDrop and you are sharing from %s\n", folderToShare)
	
	absSharedDir, err := filepath.Abs(folderToShare)
	if err != nil {
		fmt.Printf("Error resolving shared directory path: %v\n", err)
		os.Exit(1)
	}
	


	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		reader := bufio.NewReader(conn)
		
		firstLine, err := reader.ReadString('\n')
		if err != nil {
			conn.Close()
			continue
		}

		parts := strings.Fields(firstLine)
		reqPath := "/"

		if len(parts) >= 2 {
			reqPath = parts[1]
		}

		for {

			readLine, err := reader.ReadString('\n')
			if err != nil || readLine == "\r\n" || readLine == "\n" || strings.TrimSpace(readLine) == "" {
				break
			}
		}

		if reqPath == "/favicon.ico" {
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
			conn.Close()
			continue
		}

		if reqPath == "/" {
			fileList := getListInFolder(absSharedDir)
			tmpl, err := template.ParseFiles("web/index.html")
			if err != nil {
				fmt.Println("Error loading HTML template:", err)
				conn.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n\r\nError loading UI."))
				conn.Close()
				continue
			}

			templateData := struct {
				Folder string
				Files  []string
			}{
				Folder: absSharedDir,
				Files:  fileList,
			}

			var buf bytes.Buffer
			err = tmpl.Execute(&buf, templateData)
			if err != nil {
				fmt.Println("Error compiling template data:", err)
				conn.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n\r\n"))
				conn.Close()
				continue
			}
            
			status := "HTTP/1.1 200 OK\r\n"
			headers := status +
				"Content-Type: text/html; charset=utf-8\r\n" +
				fmt.Sprintf("Content-Length: %d\r\n", buf.Len()) +
				"\r\n"

			conn.Write([]byte(headers))
			buf.WriteTo(conn)
			conn.Close()

		} else {

			escapedPath, err := url.PathUnescape(reqPath)

			if err != nil {
				conn.Write([]byte("HTTP/1.1 400 Bad Request\r\nContent-Length: 11\r\n\r\nBad Request"))
				conn.Close()
				continue
			}

		
			localFileName := strings.TrimPrefix(escapedPath, "/")
			targetPath := filepath.Join(absSharedDir, localFileName)
			absTargetPath, err := filepath.Abs(targetPath)
			
			if err != nil || (!strings.HasPrefix(absTargetPath, absSharedDir+string(filepath.Separator)) && absTargetPath != absSharedDir) {
				conn.Write([]byte("HTTP/1.1 403 Forbidden\r\nContent-Length: 9\r\n\r\nForbidden"))
				conn.Close()
				continue
			}

			file, err := os.Open(absTargetPath)
			if err != nil {
				conn.Write([]byte("HTTP/1.1 404 Not Found\r\nContent-Length: 9\r\n\r\nNot Found"))
				conn.Close()
				continue
			}

			fileInfo, err := file.Stat()
			if err != nil || fileInfo.IsDir() {
				file.Close()
				conn.Write([]byte("HTTP/1.1 404 Not Found\r\nContent-Length: 9\r\n\r\nNot Found"))
				conn.Close()
				continue
			}

			fileHeader := "HTTP/1.1 200 OK\r\n" +
				"Content-Type: application/octet-stream\r\n" +
				fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n", filepath.Base(absTargetPath)) +
				fmt.Sprintf("Content-Length: %d\r\n", fileInfo.Size()) +
				"\r\n"

			conn.Write([]byte(fileHeader))

			io.Copy(conn, file)
			file.Close()
			conn.Close()
		}
	}   
}