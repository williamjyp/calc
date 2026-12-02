package model

import "time"

type Kategori struct {
	ID           int64     `json:"id"`
	KodeKategori string    `json:"kode_kategori"`
	NamaKategori string    `json:"nama_kategori"`
	Deskripsi    *string   `json:"deskripsi"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
