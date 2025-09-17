package main

import (
	ginplus "github.com/archine/gin-plus/v4"
	"github.com/archine/grpc-demo/server/listener"
)

func main() {
	ginplus.New().
		With(
			ginplus.WithEvent(
				listener.NewGrpcServerListener(),
			),
		).
		Run(ginplus.ContainerMode)
}
