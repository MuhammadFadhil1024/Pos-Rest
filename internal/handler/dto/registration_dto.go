package handler

// RegisterRequest represents the registration request payload
type RegisterRequest struct {
	Name        string `json:"name" example:"Branch Pusat"`
	CompanyName string `json:"company_name" example:"PT Maju Jaya"`
	Email       string `json:"email" example:"owner@example.com"`
	Password    string `json:"password" example:"secret123"`
	PhoneNumber string `json:"phone_number" example:"08123456789"`
	Address     string `json:"address" example:"Jl. Merdeka No. 1"`
}

// UserResponse represents the user in registration response
type UserResponse struct {
	ID          int64  `json:"id" example:"1"`
	Email       string `json:"email" example:"owner@example.com"`
	Role        string `json:"role" example:"admin"`
	PhoneNumber string `json:"phone_number" example:"08123456789"`
}

// RegisterBranchResponse represents the branch in registration response
type RegisterBranchResponse struct {
	ID          int64  `json:"branch_id" example:"2"`
	Name        string `json:"name" example:"Branch Pusat"`
	Slug        string `json:"slug" example:"branch-pusat"`
	CompanyName string `json:"company_name" example:"PT Maju Jaya"`
	Address     string `json:"address" example:"Jl. Merdeka No. 1"`
}

// RegisterData represents the data portion of registration response
type RegisterData struct {
	User   UserResponse            `json:"user"`
	Branch RegisterBranchResponse `json:"branch"`
}

// RegisterResponse represents the successful registration response
type RegisterResponse struct {
	Status  string      `json:"status" example:"success"`
	Message string      `json:"message" example:"Success Register"`
	Data    RegisterData `json:"data"`
}

// RegisterErrorResponse represents the error response for registration
type RegisterErrorResponse struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"Invalid request payload"`
}