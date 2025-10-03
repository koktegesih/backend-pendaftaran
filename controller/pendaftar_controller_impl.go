package controller

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/julienschmidt/httprouter"
	"github.com/syrlramadhan/pendaftaran-coc/dto"
	"github.com/syrlramadhan/pendaftaran-coc/service"
	"github.com/syrlramadhan/pendaftaran-coc/util"
)

type PendaftarControllerImpl struct {
	PendaftarService service.PendaftarService
}

func NewPendaftarController(pendaftarService service.PendaftarService) PendaftarController {
	return &PendaftarControllerImpl{
		PendaftarService: pendaftarService,
	}
}

func writeJSONError(w http.ResponseWriter, code int, message string) {
	response := dto.ResponseError{
		Code:    code,
		Message: message,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(response)
}

func (p *PendaftarControllerImpl) CreatePendaftar(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	// Parse multipart form
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "unable to parse form")
		return
	}

	// Ambil data form
	pendaftarRequest := dto.PendaftarRequest{
		NamaLengkap: r.FormValue("nama-lengkap"),
		Email:       r.FormValue("email"),
		NoTelp:      r.FormValue("no-telp"),
		AsalSekolah: r.FormValue("asal-sekolah"),
		PunyaLaptop: r.FormValue("punya-laptop"),
	}

	// Validasi field wajib (opsional tapi direkomendasikan)
	if pendaftarRequest.NamaLengkap == "" || pendaftarRequest.Email == "" || pendaftarRequest.NoTelp == "" {
		writeJSONError(w, http.StatusBadRequest, "nama, email, dan no telp wajib diisi")
		return
	}

	// Ambil file bukti follow
	file, handler, err := r.FormFile("bukti-follow")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "bukti follow wajib diunggah")
		return
	}
	defer file.Close()

	// Generate nama file unik (gunakan email + ekstensi)
	ext := filepath.Ext(handler.Filename)
	if ext == "" {
		ext = ".jpeg"
	}
	fileName := pendaftarRequest.Email + ext

	// Simpan file
	uploadDir := "./uploads"
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.Mkdir(uploadDir, os.ModePerm)
	}

	filePath := filepath.Join(uploadDir, fileName)
	out, err := os.Create(filePath)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "gagal menyimpan file")
		return
	}
	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "gagal memproses file")
		return
	}

	pendaftarRequest.BuktiFollow = fileName

	// Simpan ke database
	responseDTO, err := p.PendaftarService.CreatePendaftar(r.Context(), pendaftarRequest)
	if err != nil {
		// Tangani error spesifik
		if err.Error() == "email already registered" {
			writeJSONError(w, http.StatusConflict, "email sudah terdaftar")
		} else {
			writeJSONError(w, http.StatusInternalServerError, "gagal mendaftar: "+err.Error())
		}
		return
	}

	// Response sukses
	response := dto.ResponseList{
		Code:    http.StatusCreated,
		Message: "registration successful",
		Data:    responseDTO,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	util.WriteToResponseBody(w, response)
}

func (p *PendaftarControllerImpl) ReadPendaftar(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	responseDTO, err := p.PendaftarService.ReadPendaftar(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "gagal mengambil data: "+err.Error())
		return
	}

	response := dto.ResponseList{
		Code:    http.StatusOK,
		Message: "success to get data",
		Data:    responseDTO,
	}
	w.Header().Set("Content-Type", "application/json")
	util.WriteToResponseBody(w, response)
}

func (p *PendaftarControllerImpl) LoginAdmin(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var adminRequest dto.AdminRequest

	err := json.NewDecoder(r.Body).Decode(&adminRequest)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON input")
		return
	}

	token, err := p.PendaftarService.LoginAdmin(r.Context(), adminRequest)
	if err != nil {
		writeJSONError(w, http.StatusUnauthorized, err.Error())
		return
	}

	response := dto.ResponseToken{
		Code:    http.StatusOK,
		Status:  "OK",
		Token:   token,
		Message: "token generated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	util.WriteToResponseBody(w, response)
}