package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

)

// type serverResponse struct{
// 	status string
// 	contentType string
// 	contentLength string
// 	body string

// }

// func createServerResponse(s *serverResponse){
// 	fmt.Printf("%s"+ "%s" + "%s" + "%s", s.status, s.contentType, s.contentLength, s.body )
// }

func getListInFolder() []string{

   var fileList []string
   // filePath := os.Args[0]

    list, _:= os.ReadDir("./hack")
	
    // list , err:= os.ReadDir(filePath)
	// if err!= nil{
	// 	fmt.Println("This folder doesn't exist")
	// }

    if len(list) == 0{
	  fmt.Println("This folder is empty")
	
    }

    for _, file := range list{
		fmt.Println(file)
	 fileList = append(fileList, file.Name())
   }
   return  fileList
}


// The program should run ipconfig and print the ipv4 address of the pc to the screen to use on my phone

func main(){
	fmt.Println("This is goDrop for file sharing")
	listener, _ := net.Listen("tcp", ":8080")

    for{
		conn, _ := listener.Accept()
		reader := bufio.NewReader(conn)
    
		for{
			readLine , err := reader.ReadString('\n')
			fmt.Println(readLine)

			if err!= nil{
				break
			}

			if readLine == "\r\n" || readLine == "\n" || readLine == "wrap\n"{
				break
			}

		    if strings.TrimSpace(readLine) == "" {
        		break
    		}
		}

		fileList := getListInFolder()

		body := "<html><head><title>goDrop</title></head><body>"
		body += "<h1>Available Files:</h1>"

		if len(fileList) == 0 {
		body += "<p>This folder is empty or doesn't exist.</p>"

		} else {

		body += "<ul>"
		for _, fileName := range fileList {
			body += fmt.Sprintf("<li><a href=\"/%s\">%s</a></li>", fileName, fileName)
		}

		body += "</ul>"
		}
		
		body += "</body></html>"
		status := "HTTP/1.0 200 OK\r\n"	

		responseText :=  status +
		           		"Content-Type: text/html\r\n" +
						 fmt.Sprintf("Content-Length: %d\r\n", len(body))+
						//"Connection: close\r\n" +  //Keep Alive?
						 "\r\n" +
						  body 

		conn.Write([]byte(responseText))
		conn.Close()
			
	}
	
   
}