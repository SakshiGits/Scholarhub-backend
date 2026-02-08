package models

import "time"

type Scholarship struct {
	ID           int       `json:"id" db:"id"`
	Title        string    `json:"title" db:"title"`
	Award        string    `json:"award" db:"award"`
	Eligibility  string    `json:"eligibility" db:"eligibility"`
	Deadline     string    `json:"deadline" db:"deadline"`
	OfficialLink string    `json:"official_link" db:"official_link"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
