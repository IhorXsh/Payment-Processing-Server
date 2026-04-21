package main

import (
    "log"
    "net"
    "net/http"
    "google.golang.org/grpc"
    pb "payment-api/proto"
)

func main() {
    store := NewTransactionStore()

    go func() {
        log.Println("REST API running on :8080")
        if err := http.ListenAndServe(":8080", NewServer(store)); err != nil {
            log.Fatal(err)
        }
    }()

    lis, err := net.Listen("tcp", ":9090")
    if err != nil {
        log.Fatalf("Failed to listen: %v", err)
    }
    grpcServer := grpc.NewServer()
    pb.RegisterTransactionServiceServer(grpcServer, NewGRPCServer(store))

    log.Println("gRPC server running on :9090")
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("Failed to serve gRPC: %v", err)
    }
}