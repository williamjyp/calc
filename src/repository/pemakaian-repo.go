package repository

import (
	"calc/src/model"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type PemakaianRepo struct {
	conn *pgx.Conn
}

func NewPemakaianRepo(conn *pgx.Conn) *PemakaianRepo {
	return &PemakaianRepo{conn: conn}
}

func (r *PemakaianRepo) GetPemakaian(ctx context.Context) ([]model.Pemakaian, error) {
	query := `select id, id_aset, dipakai_oleh, kontak_pemakai, dipakai_tanggal, kembali_tanggal,tujuan,catatan,jumlah_digunakan, status, created_at,updated_at  from Pemakaian order by id asc`

	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("Unable to load query: %w\n", err)
	}

	defer rows.Close()

	var list []model.Pemakaian
	for rows.Next() {
		var item model.Pemakaian
		if err := rows.Scan(
			&item.ID,
			&item.DipakaiOleh,
			&item.KontakPemakai,
			&item.DipakaiTanggal,
			&item.KembaliTanggal,
			&item.Tujuan,
			&item.Catatan,
			&item.JumlahDigunakan,
			&item.Status,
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

func (r *PemakaianRepo) CreatePemakaian(ctx context.Context, input model.Pemakaian) (model.Pemakaian, error) {
	query := `
		INSERT INTO kategori (id_aset, dipakai_oleh, kontak_pemakai, dipakai_tanggal, kembali_tanggal, tujuan, catatan, jumlah_digunakan, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, id_aset, dipakai_oleh, kontak_pemakai, dipakai_tanggal, kembali_tanggal, tujuan, catatan, created_at, updated_at
	`
	var createdPemakaian model.Pemakaian

	err := r.conn.QueryRow(ctx, query, input.IDAset, input.DipakaiOleh, input.KontakPemakai, input.DipakaiTanggal, input.KembaliTanggal, input.Tujuan, input.Catatan).Scan(
		&createdPemakaian.ID,
		&createdPemakaian.IDAset,
		&createdPemakaian.DipakaiOleh,
		&createdPemakaian.KontakPemakai,
		&createdPemakaian.DipakaiTanggal,
		&createdPemakaian.KembaliTanggal,
		&createdPemakaian.Tujuan,
		&createdPemakaian.Catatan,
		&createdPemakaian.JumlahDigunakan,
		&createdPemakaian.Status,
		&createdPemakaian.CreatedAt,
		&createdPemakaian.UpdatedAt,
	)

	if err != nil {
		return model.Pemakaian{}, fmt.Errorf("Insert failed: %w", err)
	}

	return createdPemakaian, nil
}
