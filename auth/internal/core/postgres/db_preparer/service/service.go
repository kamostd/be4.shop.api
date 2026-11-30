package service

import (
	"context"
	"fmt"
	"grpc_auth/internal/core/apperrors"
	"grpc_auth/internal/domain"
)

type Config struct {
	ValidMigrationVersion int `yaml:"valid_migration_version"`
}

type SeederRepository interface {
	ApplyUsersSeeds(ctx context.Context, users []domain.Registration) error
}

type MigratorRepository interface {
	GetVersion(ctx context.Context) (int, bool, error)
}

type PwHasher interface {
	PasswordHashing(password string) ([]byte, error)
}

type Preparer struct {
	seeder   SeederRepository
	migrator MigratorRepository
	hasher   PwHasher
}

func NewPreparer(
	seeder SeederRepository,
	migrator MigratorRepository,
	hasher PwHasher,
) *Preparer {
	return &Preparer{
		seeder:   seeder,
		migrator: migrator,
		hasher:   hasher,
	}
}

func (p Preparer) Prepare(ctx context.Context, cfg Config) error {
	version, dirty, err := p.migrator.GetVersion(ctx)
	if err != nil {
		return err
	}

	if version < cfg.ValidMigrationVersion || dirty {
		return fmt.Errorf("migration in db is %v", apperrors.ErrInvalid)
	}

	mockUsers, err := DefaultUsers()
	if err != nil {
		panic(err)
	}

	mockUsersHashed := make([]domain.Registration, 0, len(mockUsers))
	for _, user := range mockUsers {
		hash, err := p.hasher.PasswordHashing(user.Password.String())
		if err != nil {
			panic(err)
		}

		mockUsersHashed = append(mockUsersHashed, domain.RestoreRegistration(
			user.Id,
			user.Login.String(),
			user.Name.String(),
			user.Surname.String(),
			user.Email.String(),
			string(hash),
			user.Phone.String(),
			user.Role.String(),
		))
	}

	if err := p.seeder.ApplyUsersSeeds(ctx, mockUsersHashed); err != nil {
		return err
	}

	return nil
}
