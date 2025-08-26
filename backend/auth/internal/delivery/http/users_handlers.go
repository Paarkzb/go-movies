package http

import (
	"encoding/json"
	"errors"
	"movies-auth.paarkz/internal/domain/models"
	"movies-auth.paarkz/internal/repository"
	"movies-auth.paarkz/internal/validator"
	"net/http"
	"time"
)

func (h *Handler) registerUserHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := h.readJSON(w, r, &input)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	user := &models.User{
		Name:      input.Name,
		Email:     input.Email,
		Activated: false,
	}

	err = user.Password.Set(input.Password)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	v := validator.New()

	if models.ValidateUser(v, user); !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = h.services.UsersService.Insert(user)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDuplicateEmail):
			v.AddError("email", "a user with this email already exists")
			h.failedValidationResponse(w, r, v.Errors)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	err = h.services.PermissionsService.AddForUser(user.ID, "movies:read")
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	token, err := h.services.TokensService.New(user.ID, 3*24*time.Hour, models.ScopeActivation)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	msgData := models.NotificationMessage{
		Type: models.RegisterUserType,
		Payload: models.NotificationPayload{
			Token:  token.Plaintext,
			UserID: user.ID,
			Email:  user.Email,
		},
	}
	msgDataRaw, err := json.Marshal(msgData)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}
	key := []byte(user.Email + "_" + token.Plaintext)

	err = h.services.BrokersService.SendNotificationMessage(key, msgDataRaw)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	err = h.writeJSON(w, http.StatusAccepted, envelope{"user": user}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) activateUserHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		TokenPlaintext string `json:"token"`
	}

	err := h.readJSON(w, r, &input)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	if models.ValidateTokenPlaintext(v, input.TokenPlaintext); !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := h.services.UsersService.GetForToken(models.ScopeActivation, input.TokenPlaintext)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRecordNotFound):
			v.AddError("token", "invalid or expired activation token")
			h.failedValidationResponse(w, r, v.Errors)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	user.Activated = true

	err = h.services.UsersService.Update(user)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrEditConflict):
			h.editConflictResponse(w, r)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	err = h.services.TokensService.DeleteAllForUser(models.ScopeActivation, user.ID)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	err = h.writeJSON(w, http.StatusOK, envelope{"user": user}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) updateUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		PasswordPlaintext string `json:"password"`
		TokenPlaintext    string `json:"token"`
	}

	err := h.readJSON(w, r, &input)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	models.ValidatePasswordPlaintext(v, input.PasswordPlaintext)
	models.ValidateTokenPlaintext(v, input.TokenPlaintext)

	if !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := h.services.UsersService.GetForToken(models.ScopePasswordReset, input.TokenPlaintext)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRecordNotFound):
			v.AddError("password", "invalid or expired password reset token")
			h.failedValidationResponse(w, r, v.Errors)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	err = user.Password.Set(input.PasswordPlaintext)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	err = h.services.UsersService.Update(user)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrEditConflict):
			h.editConflictResponse(w, r)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	err = h.services.TokensService.DeleteAllForUser(models.ScopePasswordReset, user.ID)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	env := envelope{"message": "your password was successfully reset"}

	err = h.writeJSON(w, http.StatusOK, env, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}

}
