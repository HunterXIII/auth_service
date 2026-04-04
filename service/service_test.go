package service

import (
	"context"
	"log/slog"
	"testing"

	authv1 "github.com/HunterXIII/auth_service/gen"
	"github.com/HunterXIII/auth_service/repo"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Мок для репозитория
type MockRepo struct {
	mock.Mock
}

func (m *MockRepo) CreateUser(ctx context.Context, email, password string) (*repo.User, error) {
	args := m.Called(ctx, email, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repo.User), args.Error(1)
}

func (m *MockRepo) GetByEmail(ctx context.Context, email string) (*repo.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repo.User), args.Error(1)
}

func (m *MockRepo) GetById(ctx context.Context, id int64) (*repo.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repo.User), args.Error(1)
}

func TestAuthService_Register_ValidationFail(t *testing.T) {
	// Настройка
	mockRepo := new(MockRepo)
	logger := slog.Default()
	svc := &AuthService{repo: mockRepo, logger: logger}

	// Тест: Невалидный email
	req := &authv1.RegisterRequest{Email: "invalid-email", Password: "password123"}
	resp, err := svc.Register(context.Background(), req)

	// Проверки
	assert.Nil(t, resp)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
}

func TestAuthService_Register_Success(t *testing.T) {
	mockRepo := new(MockRepo)
	svc := &AuthService{repo: mockRepo, logger: slog.Default()}

	ctx := context.Background()
	email := "test@example.com"
	pass := "password123"

	// Ожидаем, что репозиторий вызовется с этими данными
	mockRepo.On("CreateUser", ctx, email, pass).Return(&repo.User{Id: 1, Email: email}, nil)

	req := &authv1.RegisterRequest{Email: email, Password: pass}
	resp, err := svc.Register(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, int64(1), resp.Id)
	assert.Equal(t, email, resp.Email)
	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_Success(t *testing.T) {
	mockRepo := new(MockRepo)

	jwtSecret := "test-secret"
	svc := &AuthService{
		repo:      mockRepo,
		logger:    slog.Default(),
		jwtSecret: jwtSecret,
	}

	ctx := context.Background()
	email := "user@example.com"
	password := "correct-password"

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	mockUser := &repo.User{
		Id:            42,
		Email:         email,
		Password_hash: hashedPassword,
	}
	mockRepo.On("GetByEmail", ctx, email).Return(mockUser, nil)

	req := &authv1.LoginRequest{Email: email, Password: password}
	resp, err := svc.Login(ctx, req)

	assert.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)

	token, _ := jwt.Parse(resp.AccessToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})
	assert.True(t, token.Valid)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	mockRepo := new(MockRepo)
	svc := &AuthService{repo: mockRepo, logger: slog.Default()}

	ctx := context.Background()
	email := "user@example.com"

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("right-pass"), bcrypt.DefaultCost)
	mockUser := &repo.User{Id: 1, Email: email, Password_hash: hashedPassword}

	mockRepo.On("GetByEmail", ctx, email).Return(mockUser, nil)

	req := &authv1.LoginRequest{Email: email, Password: "wrong-password"}
	resp, err := svc.Login(ctx, req)

	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}
