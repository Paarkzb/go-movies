package models

const (
	RegisterUserType             = "register_user"
	CreatePasswordResetTokenType = "create_password_reset_token"
	CreateActivationTokenType    = "create_activation_token"
)

type NotificationMessage struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

type NotificationPayload struct {
	Token  string `json:"token"`
	UserID int    `json:"user_id,omitzero"`
	Email  string `json:"email"`
}
