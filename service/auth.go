package service

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	authv1 "github.com/HunterXIII/auth_service/gen"
	"github.com/HunterXIII/auth_service/repo"
	"github.com/HunterXIII/auth_service/validator"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserProvider interface {
	CreateUser(ctx context.Context, email, password string) (*repo.User, error)
	GetByEmail(ctx context.Context, email string) (*repo.User, error)
	GetById(ctx context.Context, id int64) (*repo.User, error)
}

type AuthService struct {
	authv1.UnimplementedAuthServiceServer
	repo      UserProvider
	logger    *slog.Logger
	jwtSecret string
}

func NewAuthService(repo *repo.UsersRepository, logger *slog.Logger) *AuthService {
	return &AuthService{
		repo:      repo,
		logger:    logger,
		jwtSecret: os.Getenv("SECRET"),
	}
}

func (s *AuthService) Register(ctx context.Context, request *authv1.RegisterRequest) (*authv1.User, error) {

	if err := validator.EmailValidate(request.Email); err != nil {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("Validation error: %s\n", err))
	}

	if err := validator.PasswordValidate(request.Password); err != nil {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("Validation error: %s\n", err))
	}

	user, err := s.repo.CreateUser(ctx, request.Email, request.Password)
	if err != nil {
		s.logger.Error("User wasn't create")
		return nil, status.Error(codes.Internal, "User wasn't create")
	}

	return &authv1.User{Id: user.Id, Email: user.Email}, nil
}

func (s *AuthService) Login(ctx context.Context, request *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	user, err := s.repo.GetByEmail(ctx, request.Email)
	if err == sql.ErrNoRows {
		return nil, status.Error(codes.NotFound, "User not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "User not found")
	}

	if err := bcrypt.CompareHashAndPassword(user.Password_hash, []byte(request.Password)); err != nil {
		return nil, status.Error(codes.Unauthenticated, "Invalid credntials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.Id,
		"exp": time.Now().Add(5 * time.Minute).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, status.Error(codes.Internal, "Couldn't generate token")
	}
	return &authv1.LoginResponse{AccessToken: tokenString}, nil
}

func (s *AuthService) GetUserById(ctx context.Context, request *authv1.GetUserByIdRequest) (*authv1.User, error) {
	user, err := s.repo.GetById(ctx, request.Id)
	if err == sql.ErrNoRows {
		return nil, status.Error(codes.NotFound, "User not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "User not found")
	}

	return &authv1.User{Id: user.Id, Email: user.Email}, nil
}
