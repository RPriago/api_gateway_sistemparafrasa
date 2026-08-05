package controllers

import (
	"api-gateway-skripsi/models"
	"api-gateway-skripsi/services"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ModerateText(c *gin.Context) {
	var req models.RequestPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tidak valid"})
		return
	}

	fastApiResult, err := services.CheckToxicity(req.Text)
	if err != nil {
		fmt.Println("ERROR CLASSIFIER:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal terhubung ke Classifier"})
		return
	}

	if fastApiResult.Label == 0 {
		c.JSON(http.StatusOK, models.ResponsePayload{
			OriginalText: req.Text,
			IsToxic:      false,
		})
		return
	}

	politeText, err := services.GeneratePoliteText(req.Text)
	if err != nil {
		// INI AKAN MENUNJUKKAN PENYAKIT ASLINYA DI TERMINAL
		fmt.Println("ERROR AI GROQ:", err) 
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses AI: Cek terminal peladen"})
		return
	}

	c.JSON(http.StatusOK, models.ResponsePayload{
		OriginalText: req.Text,
		IsToxic:      true,
		PoliteText:   politeText,
	})
}