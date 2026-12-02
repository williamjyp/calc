package repository

import (
	"calc/src/model"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type AsetRepo struct {
	conn *pgx.Conn
}

func NewAsetRepo(conn *pgx.Conn) *AsetRepo {
	return &AsetRepo{conn: conn}
}

func (r *AsetRepo) GetAset(ctx context.Context) ([]model.Aset, error) {
	query := `select id, kode_aset, nama_aset, nomor_seri, jumlah, deskripsi, id_kategori, created_at, updated_at from aset order by id asc`

	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("Unable to load query: %w\n", err)
	}

	defer rows.Close()

	var list []model.Aset
	for rows.Next() {
		var item model.Aset
		if err := rows.Scan(
			&item.ID,
			&item.KodeAset,
			&item.NamaAset,
			&item.NomorSeri,
			&item.Jumlah,
			&item.Deskripsi,
			&item.IDKategori,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("Scan Failed: %w\n", err)
		}
		list = append(list, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Iteration failed: %w", err)
	}

	return list, nil
}

func (r *AsetRepo) CreateAset(ctx context.Context, input model.Aset) (model.Aset, error) {
	query := `
		INSERT INTO aset (kode_aset, nama_aset, nomor_seri, jumlah, deskripsi, id_kategori)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, kode_aset, nama_aset, nomor_seri, jumlah, deskripsi, id_kategori, created_at, updated_at
	`

	var createdAset model.Aset

	err := r.conn.QueryRow(ctx, query, input.KodeAset, input.NamaAset, input.NomorSeri, input.Jumlah, input.Deskripsi, input.IDKategori).Scan(
		&createdAset.ID,
		&createdAset.KodeAset,
		&createdAset.NamaAset,
		&createdAset.NomorSeri,
		&createdAset.Jumlah,
		&createdAset.Deskripsi,
		&createdAset.IDKategori,
		&createdAset.CreatedAt,
		&createdAset.UpdatedAt,
	)

	if err != nil {
		return model.Aset{}, fmt.Errorf("Insert failed: %w", err)
	}

	return createdAset, nil

}
