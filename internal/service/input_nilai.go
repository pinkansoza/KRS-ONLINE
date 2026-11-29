// Tahap 3: admin mencatat riwayat nilai mahasiswa satu per satu (modul C).

package service

import (
	"context"
	"errors"

	"krs-online/internal/model"
)

func (s *AdminService) RiwayatNilai(ctx context.Context, studentID int) ([]model.Grade, error) {
	return s.R.Grade.Riwayat(ctx, studentID)
}

func (s *AdminService) bobot(ctx context.Context, huruf string) (float64, error) {
	skala, err := s.R.Course.SkalaNilai(ctx)
	if err != nil {
		return 0, err
	}
	for _, g := range skala {
		if g.Letter == huruf {
			return g.Point, nil
		}
	}
	return 0, salah("Nilai huruf %q tidak dikenal.", huruf)
}

// SimpanNilai input nilai per mahasiswa per MK per semester (FR-C1).
func (s *AdminService) SimpanNilai(ctx context.Context, g model.Grade) error {
	errs := FormError{}
	if g.StudentID == 0 {
		errs["student"] = "Pilih mahasiswa"
	}
	if g.CourseID == 0 {
		errs["course"] = "Pilih mata kuliah"
	}
	if g.SemesterID == 0 {
		errs["semester"] = "Pilih semester"
	}
	p, err := s.bobot(ctx, g.Letter)
	if err != nil {
		var ve *ValidasiError
		if !errors.As(err, &ve) {
			return err
		}
		errs["letter"] = "Pilih nilai huruf"
	}
	if len(errs) > 0 {
		return errs
	}
	g.Point = p
	return s.R.Grade.Simpan(ctx, g)
}

func (s *AdminService) HapusNilai(ctx context.Context, studentID, id int) error {
	return s.R.Grade.Hapus(ctx, studentID, id)
}
