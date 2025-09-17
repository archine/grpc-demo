package hello

import (
	"context"

	"github.com/archine/gin-plus/v4/component/ioc"
	"github.com/archine/grpc-demo/proto/example"
	"google.golang.org/grpc"
)

func init() {
	ioc.RegisterBeanDef(&GrpcController{})
}

type GrpcController struct {
	example.UnimplementedHelloServiceServer
	server *grpc.Server `autowire:""`
}

func (g *GrpcController) BeanPostConstruct() {
	example.RegisterHelloServiceServer(g.server, g)
}

func (g *GrpcController) SayHello(ctx context.Context, req *example.HelloRequest) (*example.HelloResponse, error) {
	if req.Name == "宋卢生" {
		return &example.HelloResponse{Message: "SB，宋卢生！"}, nil
	}

	return &example.HelloResponse{Message: "Hello " + req.Name}, nil
}
