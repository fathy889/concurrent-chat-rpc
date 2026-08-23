package main

import (
	"fmt"
	"net"
	"net/rpc"
	"sync"
)

type Message struct {
	Username string
	Content  string
}

type JoinArgs struct {
	Username  string
	ClientRPC string
}

type LeaveArgs struct {
	Username string
}

type SendMessageArgs struct {
	Username string
	Content  string
}

type Client struct {
	Username string
	RPC      *rpc.Client
}

type ChatServer struct {
	mu      sync.Mutex
	clients map[string]*Client
}

func NewChatServer() *ChatServer {
	return &ChatServer{
		clients: make(map[string]*Client),
	}
}

// Join registers a new client.
func (s *ChatServer) Join(args JoinArgs, reply *string) error {
	s.mu.Lock()

	if _, exists := s.clients[args.Username]; exists {
		s.mu.Unlock()
		return fmt.Errorf("username already exists")
	}

	clientRPC, err := rpc.Dial("tcp", args.ClientRPC)
	if err != nil {
		s.mu.Unlock()
		return fmt.Errorf("failed to connect to client: %v", err)
	}

	s.clients[args.Username] = &Client{
		Username: args.Username,
		RPC:      clientRPC,
	}

	s.mu.Unlock()

	fmt.Printf("%s joined the chat\n", args.Username)

	*reply = "joined successfully"

	s.broadcast(
		Message{
			Username: "SERVER",
			Content:  args.Username + " joined the chat",
		},
		args.Username,
	)

	return nil
}

// SendMessage broadcasts a message to all other clients.
func (s *ChatServer) SendMessage(
	args SendMessageArgs,
	reply *string,
) error {

	fmt.Printf("%s: %s\n", args.Username, args.Content)

	s.broadcast(
		Message{
			Username: args.Username,
			Content:  args.Content,
		},
		args.Username,
	)

	*reply = "message sent"

	return nil
}

// Leave removes a client.
func (s *ChatServer) Leave(args LeaveArgs, reply *string) error {
	s.mu.Lock()

	client, exists := s.clients[args.Username]

	if !exists {
		s.mu.Unlock()
		return fmt.Errorf("client not found")
	}

	delete(s.clients, args.Username)

	s.mu.Unlock()

	client.RPC.Close()

	fmt.Printf("%s left the chat\n", args.Username)

	s.broadcast(
		Message{
			Username: "SERVER",
			Content:  args.Username + " left the chat",
		},
		args.Username,
	)

	*reply = "left successfully"

	return nil
}

// broadcast sends a message to every client except the sender.
func (s *ChatServer) broadcast(msg Message, sender string) {
	s.mu.Lock()

	clients := make([]*Client, 0, len(s.clients))

	for username, client := range s.clients {
		if username != sender {
			clients = append(clients, client)
		}
	}

	s.mu.Unlock()

	for _, client := range clients {
		go func(c *Client) {
			var reply string

			err := c.RPC.Call(
				"Client.Receive",
				msg,
				&reply,
			)

			if err != nil {
				fmt.Printf(
					"Failed to send message to %s: %v\n",
					c.Username,
					err,
				)
			}
		}(client)
	}
}

func main() {
	server := NewChatServer()

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println("Failed to start server:", err)
		return
	}

	defer listener.Close()

	rpcServer := rpc.NewServer()

	err = rpcServer.Register(server)
	if err != nil {
		fmt.Println("RPC registration error:", err)
		return
	}

	fmt.Println("=================================")
	fmt.Println("   Concurrent Chat RPC Server")
	fmt.Println("=================================")
	fmt.Println("Server listening on :1234")
	fmt.Println("Waiting for clients...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}

		fmt.Println("New client connected:", conn.RemoteAddr())

		go rpcServer.ServeConn(conn)
	}
}
