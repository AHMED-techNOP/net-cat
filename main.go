package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	maxClients  = 10
	defaultPort = "8989"
)

// ASCII art for Linux logo
const linuxLogo = "Welcome to TCP-Chat!\n" +
	"         _nnnn_\n" +
	"        dGGGGMMb\n" +
	"       @p~qp~~qMb\n" +
	"       M|@||@) M|\n" +
	"       @,----.JM|\n" +
	"      JS^\\__/  qKL\n" +
	"     dZP        qKRb\n" +
	"    dZP          qKKb\n" +
	"   fZP            SMMb\n" +
	"   HZM            MMMM\n" +
	"   FqM            MMMM\n" +
	" __| \".        |\\dS\"qML\n" +
	" |    `.       | `' \\Zq\n" +
	"_)      \\.___.,|     .'\n" +
	"\\____   )MMMMMP|   .'\n" +
	"     `-'       `--'\n" +
	"[ENTER YOUR NAME]:"

// Client map and channels
var (
	clients     = map[net.Conn]string{}
	clientsLock sync.Mutex

	messages = make(chan struct {
		content string
		sender  net.Conn
		accces  string
	})
	history     []string // Slice to store message history
	historyLock sync.Mutex
)

func main() {
	port := defaultPort

	if len(os.Args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}
	if len(os.Args) == 2 {
		port = os.Args[1]
	}
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()
	fmt.Println("Listening on port:", port)

	go broadcastMessages()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		// Handle each client in a separate goroutine
		go func() {
			defer conn.Close()

			// Check if the chat room is full
			clientsLock.Lock()
			if len(clients) >= maxClients {
				conn.Write([]byte("Chat room is full. Try again later.\n"))
				clientsLock.Unlock()
				return
			}
			clientsLock.Unlock()

			// Send Linux logo and prompt for name
			conn.Write([]byte(linuxLogo))
			firsttime := true
		again:

			if !firsttime {
				conn.Write([]byte("invalid name retry :"))
			}
			reader := bufio.NewReader(conn)
			name, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			name = strings.TrimSpace(name)
			for _, s := range name {
				if !(s >= 32 && s <= 126) || len(name) > len("Hubert Blaine Wolfeschlegelsteinhausenbergerdorff Sr") {
					firsttime = false
					goto again
				}
			}
			for _, s := range clients {
				if name == s {
					firsttime = false
					goto again
				}
			}

			// Validate name
			if name == "" {
				conn.Write([]byte("Please enter a non-empty name :"))
				goto again
			}

			// Add client to the map
			clientsLock.Lock()
			clients[conn] = name
			clientsLock.Unlock()

			// Send history to the new client
			historyLock.Lock()
			for _, oldMessage := range history {
				conn.Write([]byte(oldMessage + "\n"))
			}
			historyLock.Unlock()

			// Notify other clients
			messages <- struct {
				content string
				sender  net.Conn
				accces  string
			}{
				content: fmt.Sprintf("%s has joined the chat...", name),
				sender:  conn,
			}
			// Handle communication with the client
			handleClient(conn, name)
		}()
	}
}

func handleClient(conn net.Conn, name string) {
	defer conn.Close()
	defer func() {
		clientsLock.Lock()
		delete(clients, conn)
		clientsLock.Unlock()
		messages <- struct {
			content string
			sender  net.Conn
			accces  string
		}{
			content: fmt.Sprintf("%s has left the chat.", name),
			sender:  conn,
		}
	}()

	reader := bufio.NewReader(conn)
	for {
		// Send the prompt to the client

		timestamp := time.Now().Format("2006-01-02 15:04:05")
		conn.Write([]byte(fmt.Sprintf("[%s][%s]:", timestamp, name)))

		msg, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}

		messages <- struct {
			content string
			sender  net.Conn
			accces  string
		}{
			content: fmt.Sprintf("[%s][%s]:%s", timestamp, name, msg),
			sender:  conn,
			accces:  fmt.Sprintf("[%s][%s]:%s", timestamp, name, msg),
		}
	}
}

func broadcastMessages() {
	for msg := range messages {

		historyLock.Lock()
		if len(msg.accces) != 0 {
			history = append(history, msg.accces)
		}
		historyLock.Unlock()

		clientsLock.Lock()
		for conn := range clients {
			if conn != msg.sender {
				conn.Write([]byte("\n"))
				conn.Write([]byte(msg.content + "\n"))
				timestamp := time.Now().Format("2006-01-02 15:04:05")

				conn.Write([]byte(fmt.Sprintf("[%s][%s]:", timestamp, clients[conn])))

			}
		}
		clientsLock.Unlock()
	}
}
