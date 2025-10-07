package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "grpc/proto" // 替换为你的模块名
)

func main() {
	// 连接服务器
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	
	// 创建rpc客户端
	client := pb.NewGreeterClient(conn)
 
	// 测试简单RPC
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	
	// 调用方法
	reply, err := client.SayHello(ctx, &pb.HelloRequest{Name: "World"})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}
	log.Printf("Greeting: %s", reply.GetMessage())

	// 调用方法，测试流式RPC
	stream, err := client.SayHelloStream(ctx, &pb.HelloRequest{Name: "Stream"})
	if err != nil {
		log.Fatalf("could not stream: %v", err)
	}
	
	for {
		msg, err := stream.Recv()
		if err != nil {
			break
		}
		log.Printf("Stream reply: %s", msg.GetMessage())
	}
}