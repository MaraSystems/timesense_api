package models

import (
	"time"
)

type Appointment struct {
	ID        int64     `json:"id"`
	OwnerID   int64     `json:"owner_id"`
	BookerID  int64     `json:"booker_id"`
	Title     string    `json:"title"`
	StartAt   time.Time `json:"start_at"`
	StopAt    time.Time `json:"stop_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateAppointmentRequest struct {
	OwnerID  int64     `json:"owner_id" binding:"required"`
	BookerID int64     `json:"booker_id" binding:"required"`
	Title    string    `json:"title" binding:"required"`
	StartAt  time.Time `json:"start_at" binding:"required"`
	StopAt   time.Time `json:"stop_at" binding:"required"`
}

type UpdateAppointmentRequest struct {
	ID       int64     `json:"id" binding:"required"`
	OwnerID  int64     `json:"owner_id" binding:"required"`
	BookerID int64     `json:"booker_id" binding:"required"`
	Title    string    `json:"title" binding:"required"`
	StartAt  time.Time `json:"start_at" binding:"required"`
	StopAt   time.Time `json:"stop_at" binding:"required"`
}
