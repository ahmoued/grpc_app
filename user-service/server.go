package main

import (
    "context"
    "fmt"
    "log"
    "net"

    emailpb "github.com/ahmoued/grpc-microservices/protos/emailpb"
    userpb  "github.com/ahmoued/grpc-microservices/protos/userpb"

    "github.com/google/uuid"
    "google.golang.org/grpc"
)

type UserServer struct {
    userpb.UnimplementedUserServiceServer
    users       []*userpb.User
    emailClient emailpb.EmailServiceClient
}

// CreateUser RPC
func (s *UserServer) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
    user := &userpb.User{
        Id:    uuid.NewString(),
        Name:  req.GetName(),
        Email: req.GetEmail(),
    }
    s.users = append(s.users, user)

    // Call email service
    _, err := s.emailClient.SendWelcomeEmail(ctx, &emailpb.WelcomeEmailRequest{
        Email: user.Email,
        Name:  user.Name,
    })
    if err != nil {
        return nil, err
    }

    return &userpb.CreateUserResponse{User: user}, nil
}

// ListUsers RPC
func (s *UserServer) ListUsers(req *userpb.ListUsersRequest, stream userpb.UserService_ListUsersServer) error {
    for _, user := range s.users {
        if err := stream.Send(user); err != nil {
            return err
        }
    }
    return nil
}

func main() {
    // Connect to Email service
    conn, err := grpc.Dial("localhost:50052", grpc.WithInsecure())
    if err != nil {
        log.Fatal(err)
    }
    emailClient := emailpb.NewEmailServiceClient(conn)

    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatal(err)
    }

    grpcServer := grpc.NewServer()
    userpb.RegisterUserServiceServer(grpcServer, &UserServer{
        users:       []*userpb.User{},
        emailClient: emailClient,
    })

    fmt.Println("User service running on :50051")
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatal(err)
    }
}
