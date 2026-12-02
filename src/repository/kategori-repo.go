package repository

import (
	"calc/src/model"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type KategoriRepo struct {
	conn *pgx.Conn
}

func NewKategoriRepo(conn *pgx.Conn) *KategoriRepo {
	return &KategoriRepo{conn: conn}
}

func (r *KategoriRepo) GetKategori(ctx context.Context) ([]model.Kategori, error) {
	query := `select id, kode_kategori, nama_kategori, deskripsi, created_at, updated_at from kategori order by id asc`

	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("Unable to load query: %w\n", err)
	}

	defer rows.Close()

	var list []model.Kategori
	for rows.Next() {
		var item model.Kategori
		if err := rows.Scan(
			&item.ID,
			&item.KodeKategori,
			&item.NamaKategori,
			&item.Deskripsi,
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

func (r *KategoriRepo) CreateKategori(ctx context.Context, input model.Kategori) (model.Kategori, error) {
	query := `
		INSERT INTO kategori (kode_kategori, nama_kategori, deskripsi)
		VALUES ($1, $2, $3)
		RETURNING id, kode_kategori, nama_kategori, deskripsi, created_at, updated_at
	`

	var createdKategori model.Kategori

	err := r.conn.QueryRow(ctx, query, input.KodeKategori, input.NamaKategori, input.Deskripsi).Scan(
		&createdKategori.ID,
		&createdKategori.KodeKategori,
		&createdKategori.NamaKategori,
		&createdKategori.Deskripsi,
		&createdKategori.CreatedAt,
		&createdKategori.UpdatedAt)

	if err != nil {
		return model.Kategori{}, fmt.Errorf("Insert failed: %w", err)
	}

	return createdKategori, nil
}
