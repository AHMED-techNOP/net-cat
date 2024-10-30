package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"
)

var (
	clients   = make(map[net.Conn]string) // Store clients
	clientMux sync.Mutex                  // Protects access to clients
	messages  = make(chan string)         // Channel for broadcasting messages
)

func main() {
	port := "8989" // Default port

	if len(os.Args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}
	if len(os.Args) > 1 {
		port = os.Args[1]
	}


	// Start listening on the specified port
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Listening on port:", port)

	// Start a goroutine to broadcast messages to all clients
	go broadcastMessages()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer func() {
		clientMux.Lock()
		delete(clients, conn)
		clientMux.Unlock()
		messages <- fmt.Sprintf("%s has left the chat", clients[conn])

		conn.Close()
	}()

	clientMux.Lock()
	clients[conn] = conn.RemoteAddr().String()
	clientMux.Unlock()

	messages <- fmt.Sprintf("%s has joined the chat", clients[conn])

	fmt.Fprintln(conn, "Welcome to TCP-Chat!")
	fmt.Fprintln(conn, "Enter your messages:")

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		if msg != "" {
			clientMux.Lock()
			messages <- fmt.Sprintf("%s: %s", clients[conn], msg)
			clientMux.Unlock()
		}
		if msg != "" {
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			messages <- fmt.Sprintf("[%s][%s]: %s", timestamp, clients[conn], msg)
		}
	}
}

func broadcastMessages() {
	for msg := range messages {
		clientMux.Lock()
		for client := range clients {
			fmt.Fprintln(client, msg)
		}
		clientMux.Unlock()
	}
}
