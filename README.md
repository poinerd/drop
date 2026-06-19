# goDrop

`goDrop` is a lightweight, zero-dependency local network file-sharing server built entirely from scratch in Go. It allows you to instantly view and download files from a specific folder on your PC directly to any device on your local network.

This project is a result of my foray into studying networking, HTTP protocols, and low-level TCP sockets in Go from first principles.

## Features

* **Zero Dependencies:** Pure Go standard library implementation. No bulky third-party routers, frameworks, or external libraries.
* **Instant Local Streaming:** Serves directly over your local IP network, making cross-platform access (Windows, Linux, macOS, iOS, Android) seamless via a simple web interface.
* **Lightweight & Efficient:** Compiles into a single standalone binary with near-zero runtime resource consumption.

## Architecture & Design

`goDrop` is engineered around simplicity and speed:
* **File Streaming:** Uses buffered readers and writers to stream files directly from disk, preventing memory bloat even when handling large files (like videos or compressed archives).
* **Low-Level Mastery:** Built by handling raw request processing to understand exactly what happens under the hood of network protocols.

## Project Structure

```text
.
├── main.go         # Application entry point & core logic
├── utils.go        # Networking and file system helper functions
├── web/
│   └── index.html  # Minimal, responsive UI for mobile and desktop browsers
├── go.mod
└── README.md
```
## How to get started

``` text
git clone [https://github.com/poinerd/godrop.git](https://github.com/poinerd/godrop.git)
cd godrop

go run main.go

go build -o godrop main.go
./godrop

 ```

## How to Use

```text

1. Specify a Folder: Run godrop from your terminal, passing the path to the folder you want to stream. If you leave it empty, it will default to serving your Desktop.

2. Connect: Make sure your mobile phone or secondary laptop is connected to the same Wi-Fi network.

3. Find your Local IP: Open a terminal and run ipconfig (Windows) or ifconfig (macOS/Linux) to find your local IPv4 address (e.g., 192.168.1.5).

4. Access: Open a browser on your other device and navigate to your address on port 8080 (e.g., http://192.168.1.5:8080).

5. Download: Click any file in the directory listing to instantly stream it down to your device.
```
## Future Improvements

 ```text

1. Bidirectional Sharing: Implement multipart form parsing to allow uploading files from a phone directly back to the PC folder.

2. Desktop GUI: Build a minimal, lightweight graphical user interface so users can click to share folders without touching the terminal.

3. Automatic IP Discovery: Print out the exact local IP link directly in the terminal on startup so you don't have to look up ipconfig manually.

```
## License
```text
This project is open-source and available under the MIT License.
```