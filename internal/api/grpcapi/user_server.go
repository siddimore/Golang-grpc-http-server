package grpcapi

import (
	"context"
	"errors"

	"github.com/example/go-hybrid-production/internal/model"
	"github.com/example/go-hybrid-production/internal/service"
	userpb "github.com/example/go-hybrid-production/proto/userpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserServer struct {
	userpb.UnimplementedUserServiceServer
	service *service.UserService
}

func NewUserServer(service *service.UserService) *UserServer {
	return &UserServer{service: service}
}

func (s *UserServer) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.UserResponse, error) {
	user, err := s.service.CreateUser(ctx, req.GetName(), req.GetEmail())
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toUserResponse(user), nil
}

func (s *UserServer) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.UserResponse, error) {
	user, err := s.service.GetUser(ctx, req.GetId())
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toUserResponse(user), nil
}

func (s *UserServer) ListUsers(ctx context.Context, req *userpb.ListUsersRequest) (*userpb.ListUsersResponse, error) {
	users, err := s.service.ListUsers(ctx)
	if err != nil {
		return nil, toGRPCError(err)
	}

	resp := &userpb.ListUsersResponse{
		Users: make([]*userpb.UserResponse, 0, len(users)),
	}

	for i := range users {
		resp.Users = append(resp.Users, toUserResponse(&users[i]))
	}

	return resp, nil
}

func (s *UserServer) ReplaceUser(ctx context.Context, req *userpb.ReplaceUserRequest) (*userpb.UserResponse, error) {
	user, err := s.service.ReplaceUser(ctx, req.GetId(), req.GetName(), req.GetEmail())
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toUserResponse(user), nil
}

func (s *UserServer) DeleteUser(ctx context.Context, req *userpb.DeleteUserRequest) (*userpb.DeleteUserResponse, error) {
	if err := s.service.DeleteUser(ctx, req.GetId()); err != nil {
		return nil, toGRPCError(err)
	}

	return &userpb.DeleteUserResponse{Deleted: true}, nil
}

func toUserResponse(user *model.User) *userpb.UserResponse {
	return &userpb.UserResponse{
		Id:    user.ID.Hex(),
		Name:  user.Name,
		Email: user.Email,
	}
}

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrConflict):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, service.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
