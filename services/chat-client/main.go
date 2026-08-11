package main

import (
	"grpc-bidirectional-streaming/proto/chat"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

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

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		stream, err := clien.Chat(r.Context())
		if err != nil {
			return
		}

		for {
			_, clientMessage, err := conn.ReadMessage()
			if err != nil {
				return
			}

			err = stream.Send(&chat.ChatMessage{
				Username: "Madhurima",
				Message:  string(clientMessage),
			})
			if err != nil {
				return
			}

			serverMessage, err := stream.Recv()
			if err != nil {
				return
			}

			err = conn.WriteMessage(
				websocket.TextMessage,
				[]byte(serverMessage.Message),
			)
			if err != nil {
				return
			}
		}

		// for {
		// 	err = stream.Send(&chat.ChatMessage{
		// 		Username: "Madhurima",
		// 		Message:  "Hello 1",
		// 	})
		// 	if err != nil {
		// 		log.Fatal(err)
		// 	}

		// 	msg, err := stream.Recv()
		// 	if err != nil {
		// 		log.Fatal(err)
		// 	}

		// 	log.Printf("Server: %s: %s", msg.Username, msg.Message)
		// 	err = stream.Send(&chat.ChatMessage{
		// 		Username: "Madhurima",
		// 		Message:  "Hello 2",
		// 	})
		// 	if err != nil {
		// 		log.Fatal(err)
		// 	}

		// 	msg, err = stream.Recv()
		// 	if err != nil {
		// 		log.Fatal(err)
		// 	}

		// 	log.Printf("Server: %s: %s", msg.Username, msg.Message)
		// }
	}
}
