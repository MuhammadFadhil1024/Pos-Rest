package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"pos-backend/internal/domain"
	"strconv"
	dto "pos-backend/internal/handler/dto"
)

type preloadHandler struct {
	serviceTypeService domain.ServiceTypeService
	branchService      domain.BranchService
	paymentService     domain.PaymentService
}

func NewPreloadHandler(service domain.ServiceTypeService, branch domain.BranchService, payment domain.PaymentService) *preloadHandler {
	return &preloadHandler{
		serviceTypeService: service,
		branchService:      branch,
		paymentService:     payment,
	}
}

// GetPreloadData godoc
// @Summary Get preload data for branch
// @Description Get branch, services, and menus with category_id for a specific branch
// @Tags Preload
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Branch ID"
// @Success 200 {object} handler.PreloadResponse
// @Failure 400 {object} handler.PreloadErrorResponse
// @Failure 403 {object} handler.PreloadErrorResponse
// @Failure 404 {object} handler.PreloadErrorResponse
// @Failure 500 {object} handler.PreloadErrorResponse
// @Router /preload/{id} [get]
func (h *preloadHandler) GetPreloadData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idBranch := r.PathValue("id")

	id, err := strconv.ParseInt(idBranch, 10, 64)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(dto.PreloadErrorResponse{Error: "ID not valid"})
		return
	}

	services, err := h.serviceTypeService.GetBranchServices(r.Context(), id)
	if err != nil {
		log.Print(err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.PreloadErrorResponse{Error: "Internal server error"})
		return
	}

	branch, err := h.branchService.GetUserBranch(r.Context(), id)
	if err != nil {
		log.Print(err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.PreloadErrorResponse{Error: "Branch not found or access denied"})
		return
	}

	menus, err := h.serviceTypeService.GetBranchServiceMenu(r.Context(), id)
	if err != nil {
		log.Print(err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.PreloadErrorResponse{Error: "Internal server error"})
		return
	}


	// Convert domain structs to DTO structs
	serviceResponses := make([]dto.ServiceResponse, len(services))
	for i, svc := range services {
		paymentResponses := make([]dto.PaymentResponse, len(svc.Payments))
		for j, p := range svc.Payments {
			paymentResponses[j] = dto.PaymentResponse{
				ID:        p.ID,
				ServiceID: p.ServiceID,
				BranchID:  p.BranchID,
				Name:      p.Name,
			}
		}
		serviceResponses[i] = dto.ServiceResponse{
			ID:       svc.ID,
			Name:     svc.Name,
			Icon:     svc.Icon,
			Payments: paymentResponses,
		}
	}

	menuResponses := make([]dto.ServiceMenuResponse, len(menus))
	for i, m := range menus {
		menuResponses[i] = dto.ServiceMenuResponse{
			ID:          m.ID,
			ServiceID:   m.ServiceId,
			Name:        m.Name,
			Price:       m.Price,
			Description: m.Description,
			ImagePath:   m.ImagePath,
			CategoryID:  m.CategoryID,
		}
	}

	BranchResponse := dto.BranchResponse{
		BranchID:    branch.ID,
		Name:        branch.Name,
		Slug:        branch.Slug,
		CompanyName: branch.CompanyName,
		Address:     branch.Address,
	}

	response := dto.PreloadResponse{
		Status: "success",
		Data: dto.PreloadData{
			Branch:   BranchResponse,
			Services: serviceResponses,
			Menus:    menuResponses,
		},
	}

	json.NewEncoder(w).Encode(response)
}