package model

import "time"

type Aset struct {
	ID         int64     `json:"id"`
	KodeAset   string    `json:"kode_aset"`
	NamaAset   string    `json:"nama_aset"`
	NomorSeri  *string   `json:"nomor_seri"`
	Jumlah     int32     `json:"jumlah"`
	Deskripsi  *string   `json:"deskripsi"`
	IDKategori int64     `json:"id_kategori"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
