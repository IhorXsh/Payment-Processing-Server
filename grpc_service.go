package main

import (
    context "context"
    pb "payment-api/proto"
)

type GRPCServer struct {
    store *TransactionStore
    pb.UnimplementedTransactionServiceServer
}

func NewGRPCServer(store *TransactionStore) *GRPCServer {
    return &GRPCServer{store: store}
}

func (s *GRPCServer) GetTransaction(ctx context.Context, req *pb.GetTransactionRequest) (*pb.TransactionResponse, error) {
    tx, err := s.store.Get(req.Id)
    if err != nil {
        return nil, err
    }

    return &pb.TransactionResponse{
        Id:         tx.ID,
        Amount:     tx.Amount,
        Currency:   tx.Currency,
        SenderId:   tx.SenderID,
        ReceiverId: tx.ReceiverID,
        Status:     tx.Status,
        Timestamp:  tx.CreatedAt.Unix(),
    }, nil
}