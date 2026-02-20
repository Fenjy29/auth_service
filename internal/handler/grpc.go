package handler

import (
	"context"
	"strconv"
	"strings"

	"auth_service/internal/dto"
	"auth_service/internal/repository"
	"auth_service/internal/service"
	authpb "auth_service/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type GRPCHandler struct {
	authpb.UnimplementedAuthServiceServer
	authService *service.AuthService
	repo        *repository.UserRepository
}

func NewGRPCHandler(authService *service.AuthService, repo *repository.UserRepository) *GRPCHandler {
	return &GRPCHandler{authService: authService, repo: repo}
}

func (h *GRPCHandler) Register(ctx context.Context, req *authpb.RegisterRequest) (*authpb.AuthResponse, error) {
	accessToken, refreshToken, user, err := h.authService.Register(ctx, dtoFromRegister(req))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &authpb.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         userToProto(user),
	}, nil
}

func (h *GRPCHandler) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.AuthResponse, error) {
	accessToken, refreshToken, user, err := h.authService.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		if err.Error() == "invalid credentials" {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &authpb.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         userToProto(user),
	}, nil
}

func (h *GRPCHandler) Refresh(ctx context.Context, req *authpb.RefreshRequest) (*authpb.AuthResponse, error) {
	accessToken, refreshToken, user, err := h.authService.Refresh(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	return &authpb.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         userToProto(user),
	}, nil
}

func (h *GRPCHandler) Me(ctx context.Context, _ *authpb.MeRequest) (*authpb.UserResponse, error) {
	token := extractBearerTokenFromMetadata(ctx)
	if token == "" {
		return nil, status.Error(codes.Unauthenticated, "missing bearer token")
	}

	claims, err := h.authService.VerifyAccessToken(token)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}

	user, err := h.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return userToProto(dto.NewUserResponse(user)), nil
}

func extractBearerTokenFromMetadata(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	values := md.Get("authorization")
	if len(values) == 0 {
		return ""
	}
	parts := strings.Fields(values[0])
	if len(parts) != 2 {
		return ""
	}
	if !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

func userToProto(user *dto.UserResponse) *authpb.UserResponse {
	if user == nil {
		return nil
	}
	return &authpb.UserResponse{
		Id:    int32(user.ID),
		Email: user.Email,
		Name:  user.Name,
	}
}

func dtoFromRegister(req *authpb.RegisterRequest) dto.RegisterRequest {
	if req == nil {
		return dto.RegisterRequest{}
	}
	return dto.RegisterRequest{
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
		Name:     req.GetName(),
	}
}
