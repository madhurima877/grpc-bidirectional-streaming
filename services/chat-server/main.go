package main

import (
	"grpc-bidirectional-streaming/proto/chat"
	"log"
	"net"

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
	for {
		msg, err := stream.Recv()
		if err != nil {
			return err
		}
		log.Printf("Received: %s: %s", msg.Username, msg.Message)
		if err := stream.Send(msg); err != nil {
			return err
		}
	}
}
