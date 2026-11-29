package handler

import (
	"net/http"
	"strings"

	"krs-online/internal/model"
)

type DosenForm struct {
	Dosen   model.Lecturer
	Ubah    bool
	AdaAkun bool
}

func (h *AdminHandler) daftarDosen(w http.ResponseWriter, r *http.Request, status int, galat string) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	daftar, err := h.Svc.DaftarDosen(r.Context(), q)
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, r, status, "admin/dosen_list.html",
		Halaman{Title: "Dosen", Menu: "dosen-admin", Galat: galat,
			Data: map[string]any{"Dosen": daftar, "Q": q}})
}

func (h *AdminHandler) DaftarDosen(w http.ResponseWriter, r *http.Request) {
	h.daftarDosen(w, r, http.StatusOK, "")
}

func (h *AdminHandler) FormDosenBaru(w http.ResponseWriter, r *http.Request) {
	h.tampil(w, r, http.StatusOK, "admin/dosen_form.html", "Tambah dosen", "dosen-admin",
		DosenForm{})
}

func (h *AdminHandler) SimpanDosen(w http.ResponseWriter, r *http.Request) {
	d := model.Lecturer{
		NIP:   r.PostFormValue("nip"),
		Name:  r.PostFormValue("name"),
		Email: r.PostFormValue("email"),
	}
	if err := h.Svc.TambahDosen(r.Context(), d, r.PostFormValue("password")); err != nil {
		if pesan, fe, ok := pesanValidasi(err); ok {
			h.View.Tampil(w, r, http.StatusUnprocessableEntity, "admin/dosen_form.html",
				Halaman{Title: "Tambah dosen", Menu: "dosen-admin", Galat: pesan, Errors: fe,
					Data: DosenForm{Dosen: d}})
			return
		}
		gagal(w, err)
		return
	}
	redirect(w, r, "/admin/dosen", "dibuat")
}

func (h *AdminHandler) FormDosenUbah(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r, "id")
	if !ok {
		return
	}
	d, err := h.Svc.AmbilDosen(r.Context(), id)
	if err != nil {
		gagal(w, err)
		return
	}
	h.tampil(w, r, http.StatusOK, "admin/dosen_form.html", "Ubah dosen", "dosen-admin",
		DosenForm{Dosen: d, Ubah: true, AdaAkun: d.UserID != 0})
}

func (h *AdminHandler) UbahDosen(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r, "id")
	if !ok {
		return
	}
	lama, err := h.Svc.AmbilDosen(r.Context(), id)
	if err != nil {
		gagal(w, err)
		return
	}
	d := model.Lecturer{
		ID:     id,
		UserID: lama.UserID,
		NIP:    r.PostFormValue("nip"),
		Name:   r.PostFormValue("name"),
		Email:  r.PostFormValue("email"),
	}
	if err := h.Svc.UbahDosen(r.Context(), id, d); err != nil {
		if pesan, fe, ok := pesanValidasi(err); ok {
			h.View.Tampil(w, r, http.StatusUnprocessableEntity, "admin/dosen_form.html",
				Halaman{Title: "Ubah dosen", Menu: "dosen-admin", Galat: pesan, Errors: fe,
					Data: DosenForm{Dosen: d, Ubah: true, AdaAkun: lama.UserID != 0}})
			return
		}
		gagal(w, err)
		return
	}
	redirect(w, r, "/admin/dosen", "diubah")
}

func (h *AdminHandler) HapusDosen(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r, "id")
	if !ok {
		return
	}
	if err := h.Svc.HapusDosen(r.Context(), id); err != nil {
		if pesan, _, ok := pesanValidasi(err); ok {
			h.daftarDosen(w, r, http.StatusConflict, pesan)
			return
		}
		gagal(w, err)
		return
	}
	redirect(w, r, "/admin/dosen", "dihapus")
}
