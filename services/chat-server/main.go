package main

import (
	"bufio"
	"grpc-bidirectional-streaming/proto/chat"
	"log"
	"net"
	"os"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50040")
	if err != nil {
		log.Fatalln(err)
	}
	grpcServer := grpc.NewServer()
	handler := NewHandler()

	chat.RegisterChatServiceServer(grpcServer, handler)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalln(err)
	}
}

type Handler struct {
	chat.UnimplementedChatServiceServer
}

func NewHandler() *Handler {
	return &Handler{}
}
func (h *Handler) Chat(stream chat.ChatService_ChatServer) error {
	// for {
	// 	msg, err := stream.Recv()
	// 	if err != nil {
	// 		return err
	// 	}
	// 	log.Printf("Received: %s: %s", msg.Username, msg.Message)
	// 	if err := stream.Send(msg); err != nil {
	// 		return err
	// 	}
	// }
	go func() {
		for {
			message, err := stream.Recv()
			if err != nil {
				log.Println("receive error:", err)
				return
			}

			log.Printf("Client: %s: %s", message.Username, message.Message)
			log.Println("Enter your message")
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {

		message := scanner.Text()
		err := stream.Send(&chat.ChatMessage{Username: "server", Message: message})

		if err != nil {
			return err
		}
	}
	return scanner.Err()

}
