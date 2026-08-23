package main

import (
	"bufio"
	"fmt"
	"net"
	"net/rpc"
	"os"
	"strings"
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
}

// Receive is called by the server to push messages to this client.
func (c *Client) Receive(msg Message, reply *string) error {
	fmt.Printf("\n%s: %s\n", msg.Username, msg.Content)
	fmt.Print("> ")

	*reply = "received"
	return nil
}

// startRPCServer starts the RPC server inside the client.
// The main server uses this RPC endpoint to push messages.
func startRPCServer(client *Client, listener net.Listener) {
	rpcServer := rpc.NewServer()

	err := rpcServer.RegisterName("Client", client)
	if err != nil {
		fmt.Println("Client RPC registration error:", err)
		return
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Client connection error:", err)
			continue
		}

		go rpcServer.ServeConn(conn)
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your username: ")

	username, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading username:", err)
		return
	}

	username = strings.TrimSpace(username)

	if username == "" {
		fmt.Println("Username cannot be empty.")
		return
	}

	// Start an RPC listener for server push.
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		fmt.Println("Failed to start client RPC server:", err)
		return
	}

	defer listener.Close()

	clientRPCAddress := listener.Addr().String()

	client := &Client{
		Username: username,
	}

	go startRPCServer(client, listener)

	// Connect to the main chat server.
	serverRPC, err := rpc.Dial("tcp", "localhost:1234")
	if err != nil {
		fmt.Println("Failed to connect to chat server:", err)
		return
	}

	defer serverRPC.Close()

	// Join the chat.
	var joinReply string

	err = serverRPC.Call(
		"ChatServer.Join",
		JoinArgs{
			Username:  username,
			ClientRPC: clientRPCAddress,
		},
		&joinReply,
	)

	if err != nil {
		fmt.Println("Failed to join chat:", err)
		return
	}

	fmt.Println("=================================")
	fmt.Println("Connected to chat server!")
	fmt.Println("Type your messages and press Enter.")
	fmt.Println("Type /leave to leave the chat.")
	fmt.Println("=================================")

	for {
		fmt.Print("> ")

		text, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading message:", err)
			break
		}

		text = strings.TrimSpace(text)

		if text == "" {
			continue
		}

		// Leave the chat.
		if text == "/leave" {
			var leaveReply string

			err := serverRPC.Call(
				"ChatServer.Leave",
				LeaveArgs{
					Username: username,
				},
				&leaveReply,
			)

			if err != nil {
				fmt.Println("Failed to leave chat:", err)
			}

			fmt.Println("You left the chat.")
			break
		}

		// Send a message.
		var sendReply string

		err = serverRPC.Call(
			"ChatServer.SendMessage",
			SendMessageArgs{
				Username: username,
				Content:  text,
			},
			&sendReply,
		)

		if err != nil {
			fmt.Println("Failed to send message:", err)
		}
	}
}
