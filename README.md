# gRPC Bidirectional Streaming with WebSocket Gateway

A small Go project demonstrating **gRPC bidirectional streaming** with a **WebSocket gateway** using `net/http`.

The project shows how a persistent WebSocket connection can communicate with a gRPC backend using a bidirectional stream.

## Architecture

```text
                 WebSocket
┌──────────┐  <──────────────>  ┌─────────────────┐
│ Postman  │                     │ net/http Gateway│
└──────────┘                     └────────┬────────┘
                                          │
                                          │ gRPC
                                          │ Bidirectional Stream
                                          ▼
                                  ┌─────────────────┐
                                  │   gRPC Server   │
                                  └────────┬────────┘
                                           │
                                           ▼
                                    Server Terminal
```

## Tech Stack

* Go
* gRPC
* Protocol Buffers
* WebSocket
* `net/http`
* Gorilla WebSocket
* Postman

## Features

* gRPC bidirectional streaming
* Persistent WebSocket connection
* WebSocket → gRPC message forwarding
* gRPC → WebSocket message forwarding
* Server can send messages independently
* Client can send messages independently
* Real-time communication over a long-lived connection

## Project Structure

```text
grpc-bidirectional-streaming/
│
├── proto/
│   └── chat/
│       ├── chat.proto
│       ├── chat.pb.go
│       └── chat_grpc.pb.go
│
├── services/
│   ├── chat-server/
│   │   └── main.go
│   │
│   └── chat-client/
│       └── main.go
│
├── go.mod
├── go.sum
└── README.md
```

## gRPC Streaming

The service uses a bidirectional streaming RPC:

```proto
rpc Chat(stream ChatMessage) returns (stream ChatMessage);
```

Both client and server can send and receive multiple messages over the same stream.

```text
Client ────────► Server
       Send()

Client ◄──────── Server
       Recv()
```

## WebSocket Gateway

The `net/http` gateway accepts a WebSocket connection from the client.

The gateway then creates a gRPC bidirectional stream and forwards messages between the WebSocket and gRPC connections.

```text
WebSocket Client
       │
       │ message
       ▼
WebSocket Gateway
       │
       │ stream.Send()
       ▼
gRPC Server

gRPC Server
       │
       │ stream.Send()
       ▼
WebSocket Gateway
       │
       │ WebSocket message
       ▼
WebSocket Client
```

## Running the Project

### 1. Start the gRPC server

```bash
go run services/chat-server/main.go
```

### 2. Start the WebSocket gateway

In another terminal:

```bash
go run services/chat-client/main.go
```

The gateway runs on:

```text
ws://localhost:8080/
```

## Testing with Postman

1. Open Postman.
2. Create a new **WebSocket Request**.
3. Connect to:

```text
ws://localhost:8080/
```

4. Send a message.

The message is forwarded:

```text
Postman
   ↓
WebSocket
   ↓
net/http Gateway
   ↓
gRPC Bidirectional Stream
   ↓
gRPC Server
```

The server can also send messages back through the same stream.

## Key Concepts Learned

### gRPC Bidirectional Streaming

Unlike unary RPCs, bidirectional streaming allows both sides to continuously send and receive messages.

```go
stream.Send(...)
stream.Recv()
```

### WebSocket

WebSocket provides a persistent, full-duplex connection between the client and server.

### Goroutines

To independently send and receive messages, the server can use separate goroutines:

```text
Goroutine 1
Terminal → stream.Send()

Goroutine 2
stream.Recv() → Terminal
```

This allows both directions to operate independently.

## Why Build This?

This project was built to understand:

* How gRPC bidirectional streaming works
* How long-lived connections work
* How WebSockets provide full-duplex communication
* How a WebSocket gateway can communicate with a gRPC backend
* How `Send()` and `Recv()` operate independently
* How goroutines can be used for concurrent communication

## Future Improvements

Possible extensions include:

* Authentication
* Multiple connected clients
* Broadcast messaging
* Connection management
* Graceful stream shutdown
* Message IDs and timestamps
* Dockerization
* Metrics and observability
