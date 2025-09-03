package handler

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go-backend/internal/model"
	"go-backend/internal/service"
	"go-backend/internal/util"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type AdminToursHandler struct {
	Svc service.AdminToursService
}

func NewAdminToursHandler(svc service.AdminToursService) *AdminToursHandler {
	return &AdminToursHandler{Svc: svc}
}

// GET /api/admin/my-tours
func (h *AdminToursHandler) GetAll(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "company context missing"})
		return
	}

	tours, err := h.Svc.GetAllTours(companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch tours", "error": err.Error()})
		return
	}

	// Resolve image_url for each tour (object name -> absolute URL if needed)
	for i := range tours {
		if tours[i].ImageURL == "" {
			continue
		}
		resolved, err := util.ResolveImageURL(tours[i].ImageURL)
		if err != nil {
			// Log error but keep the stored value as fallback
			fmt.Printf("warning: could not resolve image url for tour %d: %v\n", tours[i].ID, err)
			continue
		}
		tours[i].ImageURL = resolved
	}

	c.JSON(http.StatusOK, tours)
}

// POST /api/admin/my-tours (unchanged)
func (h *AdminToursHandler) Create(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "company context missing"})
		return
	}

	name := c.PostForm("name")
	description := c.PostForm("description")
	priceStr := c.PostForm("price")
	datetimeStr := c.PostForm("datetime")

	if name == "" || description == "" || priceStr == "" || datetimeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "missing required fields"})
		return
	}

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid price value", "error": err.Error()})
		return
	}

	parsedTime, err := time.Parse("2006-01-02T15:04", datetimeStr)
	if err != nil {
		parsedTime, err = time.Parse("2006-01-02T15:04:05", datetimeStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid datetime format", "error": err.Error()})
			return
		}
	}

	fileHeader, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "image is required", "error": err.Error()})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to open uploaded file", "error": err.Error()})
		return
	}

	tour := model.Tour{
		Name:        name,
		Description: description,
		Price:       price,
		Date:        parsedTime,
		CompanyID:   &companyID,
	}

	if err := h.Svc.AddTour(tour, file, fileHeader); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to add tour", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "tour created"})
}

// DELETE and Export remain the same as your existing implementations (keep unchanged)
func (h *AdminToursHandler) Delete(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "company context missing"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid tour id"})
		return
	}

	if err := h.Svc.DeleteTour(id, companyID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"message": "tour not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to delete tour", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tour deleted successfully"})
}

func (h *AdminToursHandler) Export(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "company context missing"})
		return
	}

	tours, err := h.Svc.GetAllTours(companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch tours", "error": err.Error()})
		return
	}

	f := excelize.NewFile()
	sheet := "Tours"

	index, err := f.NewSheet(sheet)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create excel sheet", "error": err.Error()})
		return
	}

	headers := []string{"ID", "Name", "Description", "Date", "Price", "Image URL"}
	for i, hname := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, hname)
	}

	for idx, t := range tours {
		row := idx + 2
		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), t.ID)
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", row), t.Name)
		_ = f.SetCellValue(sheet, fmt.Sprintf("C%d", row), t.Description)
		_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", row), t.Date.Format("2006-01-02 15:04"))
		_ = f.SetCellValue(sheet, fmt.Sprintf("E%d", row), t.Price)
		_ = f.SetCellValue(sheet, fmt.Sprintf("F%d", row), t.ImageURL)
	}

	f.SetActiveSheet(index)
	filename := fmt.Sprintf("tours_%s.xlsx", time.Now().Format("20060102"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("File-Name", filename)
	c.Status(http.StatusOK)

	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to write excel file", "error": err.Error()})
	}
}
