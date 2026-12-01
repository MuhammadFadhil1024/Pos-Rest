package handler

type PreloadResponse struct {
	Status string      `json:"status" example:"success"`
	Data   PreloadData `json:"data"`
}

type PreloadData struct {
	Branch   BranchResponse        `json:"branch"`
	Services []ServiceResponse     `json:"services"`
	Menus    []ServiceMenuResponse `json:"menus"`
}

type BranchResponse struct {
	BranchID    int64  `json:"branch_id" example:"1"`
	Name        string `json:"name" example:"Fadhil Store"`
	Slug        string `json:"slug" example:"fadhil-store"`
	CompanyName string `json:"company_name" example:""`
	Address     string `json:"address" example:""`
}

type ServiceResponse struct {
	ID       int64            `json:"id" example:"1"`
	Name     string           `json:"service_name" example:"GENERAL"`
	Icon     string           `json:"icon" example:"TESTICON"`
	Payments []PaymentResponse `json:"payments"`
}

type PaymentResponse struct {
	ID        int64  `json:"id" example:"1"`
	ServiceID int64  `json:"service_id" example:"1"`
	BranchID  int64  `json:"branch_id" example:"1"`
	Name      string `json:"name" example:"CASH"`
}

type ServiceMenuResponse struct {
	ID          int64   `json:"id" example:"1"`
	ServiceID   int64   `json:"service_id" example:"1"`
	Name        string  `json:"name" example:"ProductA"`
	Price       float64 `json:"price" example:"20000"`
	Description string  `json:"description" example:"Test"`
	ImagePath   string  `json:"image_path" example:""`
	CategoryID  *int64  `json:"category_id" example:"1"`
}

type PreloadErrorResponse struct {
	Error string `json:"error" example:"ID not valid"`
}