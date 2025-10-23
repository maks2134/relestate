package auth

import (
	"context"
	"time"
)

type GRPCServer struct {
	authpb.UnimplementedAuthServiceServer
	svc *Service
}

func NewGRPCServer(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) Register(ctx context.Context, req *authpb.RegisterRequest) (*authpb.AuthResponse, error) {
	user, tokens, err := s.svc.Register(ctx, req.Email, req.Password, req.Name)
	if err != nil {
		return nil, err
	}
	return &authpb.AuthResponse{
		User:   toPBUser(user),
		Tokens: toPBTokens(tokens),
	}, nil
}

func (s *GRPCServer) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.AuthResponse, error) {
	user, tokens, err := s.svc.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}
	return &authpb.AuthResponse{
		User:   toPBUser(user),
		Tokens: toPBTokens(tokens),
	}, nil
}

func (s *GRPCServer) Refresh(ctx context.Context, req *authpb.RefreshRequest) (*authpb.Tokens, error) {
	tokens, err := s.svc.RefreshTokens(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	return toPBTokens(tokens), nil
}

func toPBUser(u *db.User) *authpb.User {
	return &authpb.User{
		Id:    u.ID,
		Email: u.Email,
		Name:  u.Name,
		Role:  u.Role,
	}
}

func toPBTokens(t *Tokens) *authpb.Tokens {
	return &authpb.Tokens{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		ExpiresAt:    t.ExpiresAt.Unix(),
	}
}
