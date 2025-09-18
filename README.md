## Grpc demo for gin-plus

### Introduction
This is a demo project that demonstrates how to use gRPC with the gin-plus framework. It includes examples of setting up a gRPC server and client, 
as well as integrating gRPC with gin-plus for handling HTTP requests.

### Prerequisites
- Go 1.24 or later
- Protobuf compiler [protoc](https://grpc.io/docs/protoc-installation/)
- Install the gRPC Go plugin:
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### Project Structure
```
grpc-demo/
├── client/               # gRPC client implementation
├── proto/                # Protobuf definitions
├── server/               # gRPC server implementation

```

### Getting Started
#### Go mod init
Entry the each directory and run:
```bash
go mod init
```

#### Run 
Run the client and server:
