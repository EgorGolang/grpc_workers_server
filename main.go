package main

import (
	"context"
	"errors"
	"google.golang.org/grpc"
	pb "grpc_workers_server/workers/proto"
	"log"
	"net"
	"strconv"
	"sync"
)

type server struct {
	pb.UnimplementedEmployeeServiceServer
	mu        sync.Mutex
	employees map[string]*pb.Employee
	counter   int
}

func EmployeeServer() *server {
	return &server{
		employees: make(map[string]*pb.Employee),
		counter:   1,
	}
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterEmployeeServiceServer(s, EmployeeServer())

	log.Printf("gRPC cервер запущен!")
	if err = s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
func (s *server) CreateEmployee(ctx context.Context, req *pb.CreateEmployeeRequest) (*pb.CreateEmployeeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	employeeID := int64(s.counter)
	employee := &pb.Employee{
		Id:       employeeID,
		Name:     req.Name,
		Position: req.Position,
		Salary:   req.Salary,
	}
	s.employees[strconv.FormatInt(employeeID, 10)] = employee
	s.counter++
	log.Printf("created successfully : %s", employee)
	return &pb.CreateEmployeeResponse{Employee: employee}, nil
}

func (s *server) GetEmployee(ctx context.Context, req *pb.GetEmployeeRequest) (*pb.GetEmployeeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	employee, ok := s.employees[strconv.FormatInt(req.Id, 10)]
	if !ok {
		return nil, errors.New("ID not found")
	}
	return &pb.GetEmployeeResponse{Employee: employee}, nil
}

func (s *server) UpdateEmployee(ctx context.Context, req *pb.UpdateEmployeeRequest) (*pb.UpdateEmployeeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	employee, ok := s.employees[strconv.FormatInt(req.Id, 10)]
	if !ok {
		return nil, errors.New("ID not found")
	}
	employee.Name = req.Name
	employee.Position = req.Position
	employee.Salary = req.Salary
	s.employees[strconv.FormatInt(req.Id, 10)] = employee
	log.Printf("updated successfully: %v", employee)
	return &pb.UpdateEmployeeResponse{Employee: employee}, nil
}

func (s *server) DeleteEmployee(ctx context.Context, req *pb.DeleteEmployeeRequest) (*pb.DeleteEmployeeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.employees[strconv.FormatInt(req.Id, 10)]
	if !ok {
		return nil, errors.New("ID not found")
	}
	delete(s.employees, strconv.FormatInt(req.Id, 10))
	log.Printf("deleted successfully : %d", req.Id)
	return &pb.DeleteEmployeeResponse{Success: true}, nil
}
