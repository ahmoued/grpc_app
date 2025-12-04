package main

import (
    "context"
    "fmt"
    "log"
    "net"

    emailpb "github.com/ahmoued/grpc-microservices/protos/emailpb"
    "google.golang.org/grpc"
)

type EmailServer struct {
    emailpb.UnimplementedEmailServiceServer
}

// Implement the SendWelcomeEmail RPC
func (s *EmailServer) SendWelcomeEmail(ctx context.Context, req *emailpb.WelcomeEmailRequest) (*emailpb.WelcomeEmailResponse, error) {
    fmt.Println("Sending welcome email to:", req.Email)
    return &emailpb.WelcomeEmailResponse{Sent: true}, nil
}

func main() {
    lis, err := net.Listen("tcp", ":50052")
    if err != nil {
        log.Fatal(err)
    }

    grpcServer := grpc.NewServer()
    emailpb.RegisterEmailServiceServer(grpcServer, &EmailServer{})

    fmt.Println("Email service running on :50052")
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatal(err)
    }
}
