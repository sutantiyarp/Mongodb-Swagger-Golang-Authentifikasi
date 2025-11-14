package service

import (
	"errors"

	"hello-fiber/app/model"
	"hello-fiber/app/repository"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var pekerjaanRepo = repository.NewPekerjaanAlumniRepositoryMongo()

// GetAllPekerjaanAlumniService godoc
// @Summary Dapatkan semua pekerjaan alumni
// @Description Mengambil daftar semua pekerjaan alumni yang tidak dihapus dengan pagination
// @Tags Pekerjaan Alumni
// @Accept json
// @Produce json
// @Param page query int false "Nomor halaman (default: 1)"
// @Param limit query int false "Jumlah data per halaman (default: 10)"
// @Success 200 {object} model.PekerjaanListResponse "Pekerjaan alumni berhasil diambil"
// @Failure 401 {object} model.ErrorResponse "Unauthorized"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /pekerjaan [get]
// @Security BearerAuth
func GetAllPekerjaanAlumniService(c *fiber.Ctx) error {
	// Parse pagination parameters
	page := int64(c.QueryInt("page", 1))
	limit := int64(c.QueryInt("limit", 10))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	data, total, err := pekerjaanRepo.GetAllPekerjaanAlumniWithPagination(page, limit)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "Gagal mengambil data pekerjaan alumni", "error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Berhasil mengambil data pekerjaan alumni",
		"data":    data,
		"total":   total,
		"page":    page,
		"limit":   limit,
	})
}

// GetPekerjaanAlumniByIDService godoc
// @Summary Dapatkan pekerjaan alumni berdasarkan ID
// @Description Mengambil detail pekerjaan alumni spesifik
// @Tags Pekerjaan Alumni
// @Accept json
// @Produce json
// @Param id path string true "Pekerjaan ID (MongoDB ObjectID)"
// @Success 200 {object} model.PekerjaanDetailResponse "Pekerjaan berhasil diambil"
// @Failure 400 {object} model.ErrorResponse "Format ID tidak valid"
// @Failure 401 {object} model.ErrorResponse "Unauthorized"
// @Failure 404 {object} model.ErrorResponse "Pekerjaan tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /pekerjaan/{id} [get]
// @Security BearerAuth
func GetPekerjaanAlumniByIDService(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID tidak boleh kosong"})
	}

	id, err := bson.ObjectIDFromHex(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID format tidak valid"})
	}

	item, err := pekerjaanRepo.GetPekerjaanAlumniByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "message": "Pekerjaan alumni tidak ditemukan", "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Berhasil mengambil data pekerjaan alumni", "data": item})
}

// GetPekerjaanAlumniByAlumniIDService godoc
// @Summary Dapatkan pekerjaan alumni berdasarkan Alumni ID
// @Description Mengambil semua pekerjaan dari alumni tertentu
// @Tags Pekerjaan Alumni
// @Accept json
// @Produce json
// @Param alumni_id path string true "Alumni ID (MongoDB ObjectID)"
// @Success 200 {object} model.PekerjaanListResponse "Pekerjaan alumni berhasil diambil"
// @Failure 400 {object} model.ErrorResponse "Format Alumni ID tidak valid"
// @Failure 401 {object} model.ErrorResponse "Unauthorized"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /pekerjaan/alumni/{alumni_id} [get]
// @Security BearerAuth
func GetPekerjaanAlumniByAlumniIDService(c *fiber.Ctx) error {
	alumniIDStr := c.Params("alumni_id")
	if alumniIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "alumni_id tidak boleh kosong"})
	}

	alumniID, err := bson.ObjectIDFromHex(alumniIDStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "alumni_id format tidak valid"})
	}

	list, err := pekerjaanRepo.GetPekerjaanAlumniByAlumniID(alumniID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "Gagal mengambil data pekerjaan alumni dari alumni_id", "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Berhasil mengambil data pekerjaan alumni dari alumni_id", "data": list})
}

// CreatePekerjaanAlumniService godoc
// @Summary Buat pekerjaan alumni baru (Admin only)
// @Description Admin membuat data pekerjaan alumni baru
// @Tags Pekerjaan Alumni
// @Accept json
// @Produce json
// @Param body body model.CreatePekerjaanAlumniRequest true "Data pekerjaan baru"
// @Success 201 {object} model.SuccessResponse "Pekerjaan berhasil dibuat"
// @Failure 400 {object} model.ErrorResponse "Validasi gagal"
// @Failure 401 {object} model.ErrorResponse "Unauthorized"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /pekerjaan [post]
// @Security BearerAuth
func CreatePekerjaanAlumniService(c *fiber.Ctx) error {
	var req model.CreatePekerjaanAlumniRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "Request body tidak valid", "error": err.Error()})
	}

	if err := validatePekerjaanInput(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	if req.StatusPekerjaan == "" {
		req.StatusPekerjaan = "aktif"
	}

	id, err := pekerjaanRepo.CreatePekerjaanAlumni(req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "Gagal menambahkan pekerjaan alumni", "error": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "message": "Pekerjaan alumni berhasil dibuat", "id": id})
}

// UpdatePekerjaanAlumniService godoc
// @Summary Update pekerjaan alumni (Admin only)
// @Description Admin dapat update data pekerjaan alumni
// @Tags Pekerjaan Alumni
// @Accept json
// @Produce json
// @Param id path string true "Pekerjaan ID (MongoDB ObjectID)"
// @Param body body model.UpdatePekerjaanAlumniRequest true "Data yang diupdate"
// @Success 200 {object} model.SuccessResponse "Pekerjaan berhasil diupdate"
// @Failure 400 {object} model.ErrorResponse "Format ID atau data tidak valid"
// @Failure 401 {object} model.ErrorResponse "Unauthorized"
// @Failure 404 {object} model.ErrorResponse "Pekerjaan tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /pekerjaan/{id} [put]
// @Security BearerAuth
func UpdatePekerjaanAlumniService(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID tidak boleh kosong"})
	}

	id, err := bson.ObjectIDFromHex(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID format tidak valid"})
	}

	var req model.UpdatePekerjaanAlumniRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "Request body tidak valid", "error": err.Error()})
	}

	if err := validatePekerjaanUpdateInput(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	err = pekerjaanRepo.UpdatePekerjaanAlumni(id, req)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "message": "Gagal mengupdate pekerjaan alumni", "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Pekerjaan alumni berhasil diupdate"})
}

// SoftDeletePekerjaanAlumniService set is_delete pada dokumen (soft delete)
func SoftDeletePekerjaanAlumniService(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID tidak boleh kosong"})
	}

	id, err := bson.ObjectIDFromHex(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID format tidak valid"})
	}

	var body struct {
		IsDelete string `json:"is_delete"`
	}

	// Parse body, default to "hapus" (soft delete)
	if err := c.BodyParser(&body); err != nil {
		body.IsDelete = "hapus"
	}

	if body.IsDelete != "hapus" && body.IsDelete != "tidak" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "is_delete harus bernilai 'hapus' atau 'tidak'"})
	}

	isDelete := body.IsDelete == "hapus"
	if err := pekerjaanRepo.SoftDeletePekerjaanAlumni(id, isDelete); err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "message": "Gagal mengubah status is_delete", "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Status is_delete berhasil diupdate"})
}

// GetTrashedPekerjaanAlumniService godoc
// @Summary Dapatkan pekerjaan alumni yang dihapus (Trash)
// @Description Mengambil daftar pekerjaan alumni yang sudah soft delete
// @Tags Pekerjaan Alumni
// @Accept json
// @Produce json
// @Success 200 {object} model.PekerjaanListResponse "Trashed pekerjaan berhasil diambil"
// @Failure 401 {object} model.ErrorResponse "Unauthorized"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /pekerjaan/trash [get]
// @Security BearerAuth
func GetTrashedPekerjaanAlumniService(c *fiber.Ctx) error {
	data, err := pekerjaanRepo.GetTrashedPekerjaanAlumni()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "Gagal mengambil trashed items", "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Berhasil mengambil trashed items", "data": data})
}

// HardDeleteTrashedPekerjaanAlumniService godoc
// @Summary Hapus permanen pekerjaan dari trash (Admin only)
// @Description Menghapus pekerjaan yang sudah soft delete secara permanen dari database
// @Tags Pekerjaan Alumni
// @Accept json
// @Produce json
// @Param id path string true "Pekerjaan ID (MongoDB ObjectID)"
// @Success 200 {object} model.PekerjaanDetailResponse "Pekerjaan berhasil dihapus permanen"
// @Failure 400 {object} model.ErrorResponse "Format ID tidak valid"
// @Failure 401 {object} model.ErrorResponse "Unauthorized"
// @Failure 404 {object} model.ErrorResponse "Pekerjaan tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /pekerjaan/trash/{id} [delete]
// @Security BearerAuth
func HardDeleteTrashedPekerjaanAlumniService(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID tidak boleh kosong"})
	}

	id, err := bson.ObjectIDFromHex(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID format tidak valid"})
	}

	item, err := pekerjaanRepo.HardDeleteTrashedPekerjaanAlumni(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "message": "Gagal menghapus permanen atau item tidak ditemukan", "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Berhasil menghapus permanen", "data": item})
}

// RestoreTrashedPekerjaanAlumniService godoc
// @Summary Restore pekerjaan dari trash (Admin only)
// @Description Mengembalikan pekerjaan yang sudah soft delete ke status aktif
// @Tags Pekerjaan Alumni
// @Accept json
// @Produce json
// @Param id path string true "Pekerjaan ID (MongoDB ObjectID)"
// @Success 200 {object} model.PekerjaanDetailResponse "Pekerjaan berhasil direstore"
// @Failure 400 {object} model.ErrorResponse "Format ID tidak valid"
// @Failure 401 {object} model.ErrorResponse "Unauthorized"
// @Failure 404 {object} model.ErrorResponse "Pekerjaan tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /pekerjaan/trash/{id}/restore [put]
// @Security BearerAuth
func RestoreTrashedPekerjaanAlumniService(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID tidak boleh kosong"})
	}

	id, err := bson.ObjectIDFromHex(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID format tidak valid"})
	}

	item, err := pekerjaanRepo.RestoreTrashedPekerjaanAlumni(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "message": "Gagal merestore item atau item tidak ditemukan", "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Berhasil merestore item", "data": item})
}

// DeletePekerjaanAlumniService godoc
// @Summary Soft delete pekerjaan alumni (Admin only)
// @Description Menghapus pekerjaan alumni ke trash (soft delete)
// @Tags Pekerjaan Alumni
// @Accept json
// @Produce json
// @Param id path string true "Pekerjaan ID (MongoDB ObjectID)"
// @Success 200 {object} model.SuccessResponse "Pekerjaan berhasil dihapus"
// @Failure 400 {object} model.ErrorResponse "Format ID tidak valid"
// @Failure 401 {object} model.ErrorResponse "Unauthorized"
// @Failure 404 {object} model.ErrorResponse "Pekerjaan tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /pekerjaan/{id} [delete]
// @Security BearerAuth
func DeletePekerjaanAlumniService(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID tidak boleh kosong"})
	}

	id, err := bson.ObjectIDFromHex(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "ID format tidak valid"})
	}

	if err := pekerjaanRepo.SoftDeletePekerjaanAlumni(id, true); err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "message": "Gagal menghapus pekerjaan alumni", "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Pekerjaan alumni berhasil dihapus"})
}

func validatePekerjaanInput(p model.CreatePekerjaanAlumniRequest) error {
	if p.AlumniID == bson.NilObjectID {
		return errors.New("alumni_id wajib diisi dan harus valid")
	}
	if p.NamaPerusahaan == "" {
		return errors.New("nama_perusahaan wajib diisi")
	}
	if p.PosisiJabatan == "" {
		return errors.New("posisi_jabatan wajib diisi")
	}
	if p.LokasiKerja == "" {
		return errors.New("lokasi_kerja wajib diisi")
	}
	// Tanggal mulai kerja sekarang optional dan akan di-generate otomatis jika kosong

	if !p.TanggalSelesaiKerja.IsZero() && p.TanggalSelesaiKerja.Before(p.TanggalMulaiKerja.Time) {
		return errors.New("tanggal_selesai_kerja tidak boleh lebih awal dari tanggal_mulai_kerja")
	}

	return nil
}

func validatePekerjaanUpdateInput(u model.UpdatePekerjaanAlumniRequest) error {
	nothingToUpdate := u.AlumniID == nil && u.NamaPerusahaan == "" && u.PosisiJabatan == "" && u.BidangIndustri == "" && u.LokasiKerja == "" && u.GajiRange == "" && u.StatusPekerjaan == "" && u.DeskripsiPekerjaan == "" && u.TanggalMulaiKerja == nil && u.TanggalSelesaiKerja == nil

	if nothingToUpdate {
		return errors.New("tidak ada field yang diupdate")
	}

	if u.TanggalMulaiKerja != nil && u.TanggalSelesaiKerja != nil && u.TanggalSelesaiKerja.Time.Before(u.TanggalMulaiKerja.Time) {
		return errors.New("tanggal_selesai_kerja tidak boleh lebih awal dari tanggal_mulai_kerja")
	}

	return nil
}
