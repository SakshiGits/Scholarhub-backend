package repository

import (
	"context"
	"scholarship/internal/models"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateScholarship(pool *pgxpool.Pool, title string, award string, eligibility string, deadline string, officialLink string) (*models.Scholarship, error) {
	var ctx context.Context = context.Background()
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `INSERT INTO scholarships (title, award, eligibility, deadline, official_link, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, title, award, eligibility, deadline, official_link, created_at`

	var scholarship models.Scholarship

	var err error = pool.QueryRow(ctx, query, title, award, eligibility, deadline, officialLink, time.Now()).Scan(
		&scholarship.ID,
		&scholarship.Title,
		&scholarship.Award,
		&scholarship.Eligibility,
		&scholarship.Deadline,
		&scholarship.OfficialLink,
		&scholarship.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &scholarship, nil
}

// []models.Scholarship → slice of objects
func GetAllScholarships(pool *pgxpool.Pool, limit int, offset int) ([]models.Scholarship, int, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Fetch paginated scholarships
	var query string = `SELECT  DISTINCT ON (title, deadline)
	id, title, award, eligibility, deadline, official_link, created_at 
	FROM scholarships
	ORDER BY title, deadline, created_at DESC
	LIMIT $1 OFFSET $2`

	//send sql query to database
	var rows, err = pool.Query(ctx, query, limit, offset)

	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	//store the scholarship rows fetched from database
	var scholarships []models.Scholarship = []models.Scholarship{}

	for rows.Next() {
		var scholarship models.Scholarship
		err = rows.Scan(
			&scholarship.ID,
			&scholarship.Title,
			&scholarship.Award,
			&scholarship.Eligibility,
			&scholarship.Deadline,
			&scholarship.OfficialLink,
			&scholarship.CreatedAt,
		)

		if err != nil {
			return nil, 0, err
		}

		scholarships = append(scholarships, scholarship)
	}

	if rows.Err() != nil {
		return nil, 0, rows.Err()
	}
	// Get total count (for frontend pagination)
	var total int
	countQuery := `SELECT COUNT(*) FROM scholarships`
	err = pool.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return scholarships, total, nil
}

// *models.Scholarship → pointer to a single object
func GetScholarshipByID(pool *pgxpool.Pool, id int) (*models.Scholarship, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	//SQL query with a placeholder for dynamic id
	var query string = `SELECT id, title, award, eligibility, deadline, official_link, created_at 
	FROM scholarships
	WHERE id=$1`

	var scholarship models.Scholarship

	//single row returning query
	var err error = pool.QueryRow(ctx, query, id).Scan(
		&scholarship.ID,
		&scholarship.Title,
		&scholarship.Award,
		&scholarship.Eligibility,
		&scholarship.Deadline,
		&scholarship.OfficialLink,
		&scholarship.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &scholarship, nil
}
