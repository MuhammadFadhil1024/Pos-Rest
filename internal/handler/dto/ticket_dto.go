package handler

// CreateTicketItem represents a ticket item in the request
type CreateTicketItem struct {
	MenuId   int64 `json:"menu_id" example:"1"`
	Quantity int   `json:"quantity" example:"2"`
}

// CreateTicketPayment represents a ticket payment in the request
type CreateTicketPayment struct {
	PaymentTypeId int64   `json:"payment_type_id" example:"1"`
	Amount        float64 `json:"amount" example:"50000.0"`
}

// CreateTicketRequest represents the create ticket request payload
type CreateTicketRequest struct {
	BranchId  int64                `json:"branch_id" example:"1"`
	ServiceId int64                `json:"service_id" example:"2"`
	UserId    int64                `json:"user_id" example:"1"`
	Items     []CreateTicketItem   `json:"items"`
	Payments  []CreateTicketPayment `json:"payments"`
}

// TicketResponse represents the ticket in the response
type TicketResponse struct {
	ID           int64   `json:"id" example:"1"`
	BranchId     int64   `json:"branch_id" example:"1"`
	UserId       int64   `json:"user_id" example:"1"`
	ServiceId    int64   `json:"service_id" example:"2"`
	TicketNumber string  `json:"ticket_number" example:"TKT-1-001"`
	TotalAmount  float64 `json:"total_amount" example:"50000.0"`
	Status       string  `json:"status" example:"PENDING"`
}

// CreateTicketResponse represents the successful create ticket response
type CreateTicketResponse struct {
	Status string        `json:"status" example:"success"`
	Data   TicketResponse `json:"data"`
}

// CreateTicketErrorResponse represents the error response for create ticket
type CreateTicketErrorResponse struct {
	Error string `json:"error" example:"Invalid request payload"`
}