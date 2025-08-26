package services

type Services struct {
	UsersService       *UsersService
	TokensService      *TokensService
	PermissionsService *PermissionsService
	BrokersService     *BrokersService
}
