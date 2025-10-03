package validation

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/syrlramadhan/pendaftaran-coc/exception"
	"github.com/syrlramadhan/pendaftaran-coc/model"
	"github.com/syrlramadhan/pendaftaran-coc/repository"
)


func ValidateIfEmailExist(ctx context.Context, tx *sql.Tx, repo repository.PendaftarRepository, email string) error {
	exists, err := repo.EmailExists(ctx, tx, email)
	if err != nil {
		return fmt.Errorf("failed to check email existence: %w", err)
	}
	if exists {
		return exception.NewBadRequestHandler("email already exists")
	}
	return nil
}

func ValidateIfNull(pendaftar model.Pendaftar) error {
	if pendaftar.NamaLengkap == "" {
		return exception.NewBadRequestHandler("nama lengkap cannot be empty")
	}
	if pendaftar.Email == "" {
		return exception.NewBadRequestHandler("email cannot be empty")
	}
	if pendaftar.NoTelp == "" {
		return exception.NewBadRequestHandler("no telp cannot be empty")
	}
	return nil
}