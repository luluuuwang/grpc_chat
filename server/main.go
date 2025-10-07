package main

import (
	"context"
	pb "grpc/proto"
	"log"
	"net"

	"google.golang.org/grpc"
)

// 实现服务端
type server struct {
	pb.UnimplementedGreeterServer
}

// 实现简单RPC方法
func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	log.Printf("Received: %v", req.GetName())
	return &pb.HelloReply{Message: "Hello " + req.GetName()}, nil
}

// 实现服务端流式方法
func (s *server) SayHelloStream(req *pb.HelloRequest, stream pb.Greeter_SayHelloStreamServer) error {
	for i:=0; i<5; i++ {
		message := &pb.HelloReply{Message: "Hello " + req.GetName() + " #" + string(rune(i+1))}
		if err := stream.Send(message); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})

	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}


