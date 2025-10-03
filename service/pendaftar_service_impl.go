package service

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/google/uuid"
	"github.com/syrlramadhan/pendaftaran-coc/dto"
	"github.com/syrlramadhan/pendaftaran-coc/model"
	"github.com/syrlramadhan/pendaftaran-coc/repository"
	"github.com/syrlramadhan/pendaftaran-coc/util"
	"github.com/syrlramadhan/pendaftaran-coc/validation"
)

var jwtKey = []byte("secret_key")

type PendaftarServiceImpl struct {
	PendaftarRepository repository.PendaftarRepository
	DB                  *sql.DB
}

func NewPendaftarService(pendaftarRepo repository.PendaftarRepository, db *sql.DB) PendaftarService {
	return &PendaftarServiceImpl{
		PendaftarRepository: pendaftarRepo,
		DB:                  db,
	}
}

func (p *PendaftarServiceImpl) CreatePendaftar(ctx context.Context, pendaftarRequest dto.PendaftarRequest) (dto.PendaftarResponse, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return dto.PendaftarResponse{}, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer util.CommitOrRollBack(tx)

	// ✅ Gunakan validator untuk cek email
	if err := validation.ValidateIfEmailExist(ctx, tx, p.PendaftarRepository, pendaftarRequest.Email); err != nil {
		return dto.PendaftarResponse{}, err // akan berisi "email already exists" sebagai error
	}

	pendaftar := model.Pendaftar{
		Id:          uuid.New().String(),
		NamaLengkap: pendaftarRequest.NamaLengkap,
		Email:       pendaftarRequest.Email,
		NoTelp:      pendaftarRequest.NoTelp,
		BuktiFollow: pendaftarRequest.BuktiFollow,
		AsalSekolah: pendaftarRequest.AsalSekolah,
		PunyaLaptop: pendaftarRequest.PunyaLaptop,
	}

	// ✅ Gunakan validator untuk cek field wajib
	if err := validation.ValidateIfNull(pendaftar); err != nil {
		return dto.PendaftarResponse{}, err
	}

	createdPendaftar, err := p.PendaftarRepository.CreatePendaftar(ctx, tx, pendaftar)
	if err != nil {
		return dto.PendaftarResponse{}, fmt.Errorf("failed to create pendaftar: %w", err)
	}

	return util.ToPendaftarResponse(createdPendaftar), nil
}

func (p *PendaftarServiceImpl) ReadPendaftar(ctx context.Context) ([]dto.PendaftarResponse, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer util.CommitOrRollBack(tx)

	pendaftarList, err := p.PendaftarRepository.ReadPendaftar(ctx, tx)
	if err != nil {
		return nil, fmt.Errorf("failed to read pendaftars: %w", err)
	}

	return util.ToPendaftarListResponse(pendaftarList), nil
}

type Claims struct {
	User string `json:"username"`
	jwt.StandardClaims
}

func (p *PendaftarServiceImpl) GenerateJWT(username string) (string, error) {
	expirationTime := time.Now().Add(5 * time.Minute)
	claims := &Claims{
		User: username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
			Issuer:    "go-auth-example",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}

func (p *PendaftarServiceImpl) LoginAdmin(ctx context.Context, adminRequest dto.AdminRequest) (string, error) {
	userAdmin := os.Getenv("USER_ADMIN")
	passAdmin := os.Getenv("PASS_ADMIN")

	if userAdmin == "" || passAdmin == "" {
		return "", fmt.Errorf("admin credentials not configured in environment")
	}

	if userAdmin != adminRequest.User || passAdmin != adminRequest.Pass {
		return "", fmt.Errorf("invalid username or password")
	}

	token, err := p.GenerateJWT(adminRequest.User)
	if err != nil {
		return "", fmt.Errorf("failed to generate JWT token: %w", err)
	}

	return token, nil
}