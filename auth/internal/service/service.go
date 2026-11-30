package service

import (
	"context"
	"grpc_auth/internal/domain"
	"grpc_auth/internal/domain/notification"
	"grpc_auth/internal/domain/types"

	"github.com/google/uuid"
)

type UserRepository interface {
	ChangePasswordByEmail(ctx context.Context, hash types.Password, email types.Email) (notification.PasswordChange, error)
	FindAuthByLogin(ctx context.Context, login types.Login) (domain.Auth, error)
	SaveUser(ctx context.Context, user domain.Registration) error
}

type Hasher interface {
	CompareHashAndPassword(hash string, password string) error
	PasswordHashing(password string) ([]byte, error)
}

type TokenProvider interface {
	GenAccessToken(userId uuid.UUID, role string) (string, error)
	GetIdFromAccessToken(access string) (uuid.UUID, error)
	ValidateAccess(access string) error
}

type NotificationDispatcher interface {
	SendRestorePassword(user notification.PasswordChange) error
}

type UserService struct {
	repository  UserRepository
	hasher      Hasher
	token       TokenProvider
	notificator NotificationDispatcher
}

func NewUserService(
	repository UserRepository,
	hasher Hasher,
	token TokenProvider,
	notificator NotificationDispatcher,
) *UserService {
	return &UserService{
		repository:  repository,
		hasher:      hasher,
		token:       token,
		notificator: notificator,
	}
}

func (u UserService) Registration(ctx context.Context, reg domain.Registration) (string, error) {
	password, err := u.hasher.PasswordHashing(reg.Password.String())
	if err != nil {
		return "", err
	}

	regHashed := domain.RestoreRegistration(
		reg.Id,
		reg.Login.String(),
		reg.Name.String(),
		reg.Surname.String(),
		reg.Email.String(),
		string(password),
		reg.Phone.String(),
		string(reg.Role),
	)

	if err := u.repository.SaveUser(ctx, regHashed); err != nil {
		return "", err
	}

	token, err := u.token.GenAccessToken(reg.Id, reg.Role.String())
	if err != nil {
		return "", err
	}

	return token, nil
}

func (u UserService) Authentication(ctx context.Context, authFromUser domain.Credentials) (string, error) {
	authFromDB, err := u.repository.FindAuthByLogin(ctx, authFromUser.Login)
	if err != nil {
		return "", err
	}

	if err := u.hasher.CompareHashAndPassword(authFromDB.Cred.Password.String(), authFromUser.Password.String()); err != nil {
		return "", err
	}

	token, err := u.token.GenAccessToken(authFromDB.Id, authFromDB.Role.String())
	if err != nil {
		return "", err
	}

	return token, nil
}

func (u UserService) RestorePasswrod(ctx context.Context, email types.Email) error {
	generatedPassword, err := types.GeneratePassword()
	if err != nil {
		return err
	}

	user, err := u.repository.ChangePasswordByEmail(ctx, generatedPassword, email)
	if err != nil {
		return err
	}

	if err := u.notificator.SendRestorePassword(user); err != nil {
		return err
	}

	return nil
}

func (u UserService) ValidateToken(token string) error {
	return u.token.ValidateAccess(token)
}
