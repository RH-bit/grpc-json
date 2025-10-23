package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"

	"grpcjson/grpcjsonpb"
)

type server struct {
	grpcjsonpb.UnimplementedDataServiceServer
}

func (s *server) SendData(ctx context.Context, d *grpcjsonpb.Data) (*grpcjsonpb.Empty, error) {
	j, _ := protojson.Marshal(d)
	fmt.Println("Server received JSON:", string(j))
	return &grpcjsonpb.Empty{}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	gs := grpc.NewServer()
	grpcjsonpb.RegisterDataServiceServer(gs, &server{})

	log.Println("server listening on :50051")
	if err := gs.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
