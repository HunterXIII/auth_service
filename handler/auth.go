package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/HunterXIII/auth_service/notification"
	"github.com/HunterXIII/auth_service/repo"
	"github.com/HunterXIII/auth_service/validator"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
}

type User struct {
	Id    int64  `json:"id"`
	Email string `json:"email"`
}

type UsersHandler struct {
	repo      *repo.UsersRepository
	logger    *slog.Logger
	jwtSecret []byte
	producer  *notification.NotificationProducer
}

func NewUsersHandler(repo *repo.UsersRepository, logger *slog.Logger, n *notification.NotificationProducer) *UsersHandler {
	return &UsersHandler{
		repo:      repo,
		logger:    logger,
		jwtSecret: []byte(os.Getenv("SECRET")),
		producer:  n,
	}
}

func (h *UsersHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var userRegister LoginRequest
		err := json.NewDecoder(r.Body).Decode(&userRegister)
		if err != nil {
			h.logger.Error("Parsing error", "error", err)
			WriteJson(http.StatusBadRequest, fmt.Sprintf("Parsing error: %s\n", err), w)
			return
		}

		if err := validator.EmailValidate(userRegister.Email); err != nil {
			WriteJson(http.StatusBadRequest, fmt.Sprintf("Validation error: %s\n", err), w)
			return
		}

		if err := validator.PasswordValidate(userRegister.Password); err != nil {
			WriteJson(http.StatusBadRequest, fmt.Sprintf("Validation error: %s\n", err), w)
			return
		}

		user, err := h.repo.CreateUser(r.Context(), userRegister.Email, userRegister.Password)
		if err != nil {
			WriteJson(http.StatusInternalServerError, "User wasn't created", w)
			return
		}

		h.producer.Publish(r.Context(), notification.Notification{
			UserId:  user.Id,
			Email:   user.Email,
			Title:   "Welcome!",
			Content: "Thanks for registering",
		})
		WriteJson(http.StatusCreated, User{Id: user.Id, Email: user.Email}, w)
	}
}

func (h *UsersHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var userLogin LoginRequest
		err := json.NewDecoder(r.Body).Decode(&userLogin)
		if err != nil {
			h.logger.Error("Parsing error", "error", err)
			WriteJson(http.StatusBadRequest, fmt.Sprintf("Parsing error: %s\n", err), w)
			return
		}

		user, err := h.repo.GetByEmail(r.Context(), userLogin.Email)
		if err == sql.ErrNoRows {
			WriteJson(http.StatusNotFound, "User not found", w)
			return
		}
		if err != nil {
			WriteJson(http.StatusInternalServerError, "User not found", w)
			return
		}

		if err := bcrypt.CompareHashAndPassword(user.Password_hash, []byte(userLogin.Password)); err != nil {
			WriteJson(http.StatusUnauthorized, "Invalid credentials", w)
			return
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": user.Id,
			"exp": time.Now().Add(5 * time.Minute).Unix(),
		})

		tokenString, err := token.SignedString([]byte(h.jwtSecret))
		if err != nil {
			WriteJson(http.StatusInternalServerError, fmt.Sprintf("Couldn't generate token: %s", err), w)
			return
		}

		WriteJson(http.StatusOK, LoginResponse{AccessToken: tokenString}, w)
	}
}

func (h *UsersHandler) GetUserById() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			WriteJson(http.StatusBadRequest, "'id' must be integer", w)
			return
		}

		user, err := h.repo.GetById(r.Context(), int64(id))
		if err == sql.ErrNoRows {
			WriteJson(http.StatusNotFound, "User not found", w)
			return
		}
		if err != nil {
			WriteJson(http.StatusInternalServerError, "User not found", w)
			return
		}

		WriteJson(http.StatusCreated, User{Id: user.Id, Email: user.Email}, w)

	}
}
