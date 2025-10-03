package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/syrlramadhan/pendaftaran-coc/model"
)

type PendaftarRepositoryImpl struct{}

func NewPendaftarRepository() PendaftarRepository {
	return &PendaftarRepositoryImpl{}
}

func (p *PendaftarRepositoryImpl) CreatePendaftar(ctx context.Context, tx *sql.Tx, pendaftar model.Pendaftar) (model.Pendaftar, error) {
	query := `INSERT INTO pendaftars (id, nama_lengkap, email, no_telp, bukti_follow, asal_sekolah, punya_laptop) VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := tx.ExecContext(ctx, query,
		pendaftar.Id,
		pendaftar.NamaLengkap,
		pendaftar.Email,
		pendaftar.NoTelp,
		pendaftar.BuktiFollow,
		pendaftar.AsalSekolah,
		pendaftar.PunyaLaptop,
	)
	if err != nil {
		return pendaftar, fmt.Errorf("failed to insert pendaftar: %w", err)
	}

	return pendaftar, nil
}

func (p *PendaftarRepositoryImpl) ReadPendaftar(ctx context.Context, tx *sql.Tx) ([]model.Pendaftar, error) {
	query := `SELECT id, nama_lengkap, email, no_telp, bukti_follow, asal_sekolah, punya_laptop FROM pendaftars`

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query pendaftars: %w", err)
	}
	defer rows.Close()

	var pendaftars []model.Pendaftar
	for rows.Next() {
		var pendaftar model.Pendaftar
		err := rows.Scan(
			&pendaftar.Id,
			&pendaftar.NamaLengkap,
			&pendaftar.Email,
			&pendaftar.NoTelp,
			&pendaftar.BuktiFollow,
			&pendaftar.AsalSekolah,
			&pendaftar.PunyaLaptop,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan pendaftar row: %w", err)
		}
		pendaftars = append(pendaftars, pendaftar)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return pendaftars, nil
}

func (p *PendaftarRepositoryImpl) EmailExists(ctx context.Context, tx *sql.Tx, email string) (bool, error) {
	var count int
	query := `SELECT COUNT(1) FROM pendaftars WHERE email = ?`
	err := tx.QueryRowContext(ctx, query, email).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}
	return count > 0, nil
}