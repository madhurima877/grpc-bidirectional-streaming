package main

import (
	"grpc-bidirectional-streaming/proto/chat"
	"log"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50040", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := chat.NewChatServiceClient(conn)
	http.HandleFunc("/", ChatHandler(client))
	http.ListenAndServe(":8080", nil)
}

func ChatHandler(clien chat.ChatServiceClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stream, err := clien.Chat(r.Context())
		if err != nil {
			log.Fatal(err)
		}
		for {
			err = stream.Send(&chat.ChatMessage{
				Username: "Madhurima",
				Message:  "Hello 1",
			})
			if err != nil {
				log.Fatal(err)
			}

			msg, err := stream.Recv()
			if err != nil {
				log.Fatal(err)
			}

			log.Printf("Server: %s: %s", msg.Username, msg.Message)
			err = stream.Send(&chat.ChatMessage{
				Username: "Madhurima",
				Message:  "Hello 2",
			})
			if err != nil {
				log.Fatal(err)
			}

			msg, err = stream.Recv()
			if err != nil {
				log.Fatal(err)
			}

			log.Printf("Server: %s: %s", msg.Username, msg.Message)
		}
	}
}
