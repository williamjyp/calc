package model

import "time"

type Pemakaian struct {
	ID              int64     `json:"id"`
	IDAset          int64     `json:"id_aset"`
	DipakaiOleh     string    `json:"dipakai_oleh"`
	KontakPemakai   string    `json:"kontak_pemakai"`
	DipakaiTanggal  time.Time `json:"dipakai_tanggal"`
	KembaliTanggal  time.Time `json:"kembali_tanggal"`
	Tujuan          *string   `json:"tujuan"`
	Catatan         *string   `json:"catatan"`
	JumlahDigunakan int64     `json:"jumlah_diguanakan"`
	Status          int16     `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
