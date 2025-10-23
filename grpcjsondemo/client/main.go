package main

import (
	"context"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"

	"grpcjson/grpcjsonpb"
)

func main() {
	//https://pkg.go.dev/google.golang.org/grpc#NewClient
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	client := grpcjsonpb.NewDataServiceClient(conn)

	//https://pkg.go.dev/os#ReadFile
	b, err := os.ReadFile("input.json")
	if err != nil {
		log.Fatalf("read file: %v", err)
	}

	//https://pkg.go.dev/google.golang.org/protobuf@v1.36.10/encoding/protojson#Unmarshal
	var d grpcjsonpb.Data
	if err := protojson.Unmarshal(b, &d); err != nil {
		log.Fatalf("unmarshal json to proto: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = client.SendData(ctx, &d)
	if err != nil {
		log.Fatalf("SendData: %v", err)
	}

	log.Println("client: sent data")
}
