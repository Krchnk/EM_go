package model

import (
	"time"

	"github.com/google/uuid"
)

// Subscription represents an online subscription record.
type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateRequest is the body for creating a subscription.
type CreateRequest struct {
	ServiceName string  `json:"service_name" example:"Yandex Plus"`
	Price       int     `json:"price"        example:"400"`
	UserID      string  `json:"user_id"      example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string  `json:"start_date"   example:"07-2025"`
	EndDate     *string `json:"end_date"     example:"12-2025"`
}

// UpdateRequest is the body for updating a subscription.
type UpdateRequest struct {
	ServiceName string  `json:"service_name" example:"Yandex Plus"`
	Price       int     `json:"price"        example:"500"`
	UserID      string  `json:"user_id"      example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string  `json:"start_date"   example:"07-2025"`
	EndDate     *string `json:"end_date"     example:"12-2025"`
}

// ListFilter defines optional filters for listing subscriptions.
type ListFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
}

// CostFilter defines filters for the cost aggregation query.
type CostFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	From        time.Time
	To          time.Time
}

// CostResponse is the response body for the cost endpoint.
type CostResponse struct {
	TotalCost int `json:"total_cost" example:"1200"`
}

// SubscriptionResponse is the public representation of a Subscription.
type SubscriptionResponse struct {
	ID          uuid.UUID `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     *string   `json:"end_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

const DateLayout = "01-2006"

// ToResponse converts a Subscription to its public representation.
func (s *Subscription) ToResponse() SubscriptionResponse {
	resp := SubscriptionResponse{
		ID:          s.ID,
		ServiceName: s.ServiceName,
		Price:       s.Price,
		UserID:      s.UserID,
		StartDate:   s.StartDate.Format(DateLayout),
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
	if s.EndDate != nil {
		d := s.EndDate.Format(DateLayout)
		resp.EndDate = &d
	}
	return resp
}
