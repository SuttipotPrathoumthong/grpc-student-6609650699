package main

import (
	"context"
	"log"
	"time"

	pb "grpc-student/studentpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewStudentServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	log.Println("--- Student Info (GetStudent) ---")
	res, err := client.GetStudent(ctx, &pb.StudentRequest{Id: 101})
	if err != nil {
		log.Fatalf("Error calling GetStudent: %v", err)
	}
	log.Printf("ID: %d", res.Id)
	log.Printf("Name: %s", res.Name)
	log.Printf("Major: %s", res.Major)
	log.Printf("Email: %s", res.Email)
	log.Printf("Phone: %s", res.Phone)

	log.Println("\n--- Student List (ListStudents) ---")
	listRes, err := client.ListStudents(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("Error calling ListStudents: %v", err)
	}
	for _, s := range listRes.Student {
		log.Printf("- ID: %d, Name: %s, Phone: %s", s.Id, s.Name, s.Phone)
	}
}