package main

import (
    "context"
    "fmt"
    "log"

    userpb "github.com/ahmoued/grpc-microservices/protos/userpb"
    "google.golang.org/grpc"
)

func main() {
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    client := userpb.NewUserServiceClient(conn)

    resp, err := client.CreateUser(context.Background(), &userpb.CreateUserRequest{
        Name:  "Alice",
        Email: "alice@example.com",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("User created:", resp.User.Id, resp.User.Name, resp.User.Email)
}
