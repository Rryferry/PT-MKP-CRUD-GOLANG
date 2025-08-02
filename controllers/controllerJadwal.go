package controllers

import (
	"crud-jadwal/database"
	"crud-jadwal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GET /jadwal - Ambil semua data jadwal
func GetAllJadwal(c *gin.Context) {
    var jadwal []models.Jadwal
    result := database.DB.Find(&jadwal)
    if result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
        return
    }
    c.JSON(http.StatusOK, jadwal)
}

// GET /jadwal/:id - Ambil jadwal berdasarkan ID
func GetJadwalByID(c *gin.Context) {
    id := c.Param("id")
    var jadwal models.Jadwal

    result := database.DB.First(&jadwal, id)
    if result.Error != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
        return
    }

    c.JSON(http.StatusOK, jadwal)
}

// POST /jadwal - Tambah data baru
func CreateJadwal(c *gin.Context) {
    var input models.Jadwal

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    result := database.DB.Create(&input)
    if result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
        return
    }

    c.JSON(http.StatusCreated, input)
}

// PUT /jadwal/:id - Update data
func UpdateJadwal(c *gin.Context) {
    id := c.Param("id")
    var jadwal models.Jadwal

    if err := database.DB.First(&jadwal, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
        return
    }

    var input models.Jadwal
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    jadwal.Film = input.Film
    jadwal.Tanggal = input.Tanggal
    jadwal.Jam = input.Jam
    jadwal.Studio = input.Studio

    database.DB.Save(&jadwal)
    c.JSON(http.StatusOK, jadwal)
}

// DELETE /jadwal/:id - Hapus data
func DeleteJadwal(c *gin.Context) {
    id := c.Param("id")
    var jadwal models.Jadwal

    if err := database.DB.First(&jadwal, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
        return
    }

    database.DB.Delete(&jadwal)
    c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}
