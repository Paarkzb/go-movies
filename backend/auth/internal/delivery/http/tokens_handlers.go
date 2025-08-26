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

func (h *Handler) createActivationTokenHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email string `json:"email"`
	}

	err := h.readJSON(w, r, &input)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	if models.ValidateEmail(v, input.Email); !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := h.services.UsersService.GetByEmail(input.Email)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRecordNotFound):
			v.AddError("email", "no matching email address found")
			h.failedValidationResponse(w, r, v.Errors)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	if user.Activated {
		v.AddError("email", "user already been activated")
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	token, err := h.services.TokensService.New(user.ID, 3*24*time.Hour, models.ScopeActivation)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	msgData := models.NotificationMessage{
		Type: models.CreateActivationTokenType,
		Payload: models.NotificationPayload{
			Token: token.Plaintext,
			Email: user.Email,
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

	env := envelope{"message": "an email will be send to you containing activation instructions"}

	err = h.writeJSON(w, http.StatusAccepted, env, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}
}

func (h *Handler) createAuthenticationTokenHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := h.readJSON(w, r, &input)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	models.ValidateEmail(v, input.Email)
	models.ValidatePasswordPlaintext(v, input.Password)

	if !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := h.services.UsersService.GetByEmail(input.Email)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRecordNotFound):
			h.invalidCredentialsResponse(w, r)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	match, err := user.Password.Matches(input.Password)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	if !match {
		h.invalidCredentialsResponse(w, r)
		return
	}

	token, err := h.services.TokensService.New(user.ID, 24*time.Hour, models.ScopeAuthentication)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	err = h.writeJSON(w, http.StatusCreated, envelope{"authentication_token": token}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) createPasswordResetTokenHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email string `json:"email"`
	}

	err := h.readJSON(w, r, &input)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	if models.ValidateEmail(v, input.Email); !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := h.services.UsersService.GetByEmail(input.Email)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRecordNotFound):
			v.AddError("email", "no matching email address found")
			h.failedValidationResponse(w, r, v.Errors)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	if !user.Activated {
		v.AddError("email", "user account must be activated")
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	token, err := h.services.TokensService.New(user.ID, 45*time.Minute, models.ScopePasswordReset)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	msgData := models.NotificationMessage{
		Type: models.CreatePasswordResetTokenType,
		Payload: models.NotificationPayload{
			Token: token.Plaintext,
			Email: user.Email,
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

	env := envelope{"message": "an email will be send to you containing password reset instructions"}

	err = h.writeJSON(w, http.StatusAccepted, env, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}
