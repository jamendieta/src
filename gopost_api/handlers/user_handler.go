package handlers

import (
	"net/http"

	"github.com/jamendieta/gopost-api/models"
	"github.com/jamendieta/gopost-api/server"
	"github.com/jamendieta/gopost-api/services"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) SignUpHandler(c *server.Context) {
	var req models.SignupInput
	if err := c.BindJSON(&req); err != nil {
		RespondError(c, NewAppError(400, "Invalid request payload"))
		return
	}

	if req.Email == "" || req.Password == "" || req.Username == "" {
		RespondError(c, NewAppError(400, "Email, password and username are required"))
		return
	}

	user, err := h.userService.SignUp(c.Context(), req.Email, req.Password, req.Username)
	if err != nil {
		RespondError(c, NewAppError(400, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "User created successfully",
		"user": map[string]interface{}{
			"id":    user.ID,
			"name":  user.Username,
			"email": user.Email,
		},
	})
}

func (h *UserHandler) LoginHandler(c *server.Context) {
	var req models.LoginInput
	if err := c.BindJSON(&req); err != nil {
		RespondError(c, NewAppError(http.StatusBadRequest, "Invalid request payload"))
		return
	}

	if req.Email == "" || req.Password == "" {
		RespondError(c, NewAppError(http.StatusBadRequest, "Email and password are required"))
		return
	}

	token, err := h.userService.SignIn(c.Context(), req.Email, req.Password)
	if err != nil {
		RespondError(c, NewAppError(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Login successful",
		"token":   token,
	})
}

func (h *UserHandler) GetProfileHandler(c *server.Context) {
	userId := c.GetUserID()
	user, err := h.userService.GetUserById(c.Context(), userId)
	if err != nil {
		RespondError(c, NewAppError(http.StatusInternalServerError, "Failed to retrieve user profile"))
		return
	}
	c.JSON(http.StatusOK, map[string]interface{}{
		"user": map[string]interface{}{
			"id":    user.ID,
			"name":  user.Username,
			"email": user.Email,
		},
	})
}
