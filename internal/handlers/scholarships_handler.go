package handlers

import (
	"net/http"
	"scholarship/internal/repository"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateScholarshipInput struct {
	Title        string `json:"title" binding:"required"`
	Award        string `json:"award" binding:"required"`
	Eligibility  string `json:"eligibility" binding:"required"`
	Deadline     string `json:"deadline" binding:"required"`
	OfficialLink string `json:"official_link" binding:"required,url"`
}

func CreateScholarshipHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input CreateScholarshipInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		scholarship, err := repository.CreateScholarship(pool, input.Title, input.Award, input.Eligibility, input.Deadline, input.OfficialLink)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create scholarship"})
			return
		}
		c.JSON(http.StatusCreated, scholarship)
	}

}

func GetAllScholarshipsHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if err != nil || page < 1 {
			page = 1
		}

		limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
		if err != nil || limit < 1 {
			limit = 10
		}

		offset := (page - 1) * limit

		scholarships, totalCount, err := repository.GetAllScholarships(pool, limit, offset)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		totalPages := (totalCount + limit - 1) / limit

		c.JSON(http.StatusOK, gin.H{
			"data": scholarships,
			"pagination": gin.H{
				"page":        page,       // current page
				"limit":       limit,      // items per page
				"total":       totalCount, // total scholarships
				"total_pages": totalPages, // total pages available
			},
		})
	}
}

func GetScholarshipByIDHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		// "2" -> return 2 as integer and nil meaning successful conversion (2,nil)
		//"a" -> 0, error (invalid syntax)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid scholarship ID"})
			return
		}

		scholarship, err := repository.GetScholarshipByID(pool, id)
		if err != nil {
			if err == pgx.ErrNoRows {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Scholarship not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

		c.JSON(http.StatusOK, scholarship)
	}
}
