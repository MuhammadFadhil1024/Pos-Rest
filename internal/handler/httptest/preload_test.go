package httptest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"pos-backend/internal/domain"
	handler "pos-backend/internal/handler/http"
)

type MockServiceTypeService struct {
	GetBranchServicesFunc    func(ctx context.Context, id int64) ([]*domain.Service, error)
	GetBranchServiceMenuFunc func(ctx context.Context, branch_id int64) ([]*domain.ServiceMenu, error)
}

func (m *MockServiceTypeService) GetBranchServices(ctx context.Context, id int64) ([]*domain.Service, error) {
	if m.GetBranchServicesFunc != nil {
		return m.GetBranchServicesFunc(ctx, id)
	}
	return nil, errors.New("not implemented")
}

func (m *MockServiceTypeService) GetBranchServiceMenu(ctx context.Context, branch_id int64) ([]*domain.ServiceMenu, error) {
	if m.GetBranchServiceMenuFunc != nil {
		return m.GetBranchServiceMenuFunc(ctx, branch_id)
	}
	return nil, nil
}

type MockBranchServicePreload struct {
	GetUserBranchesFunc func(ctx context.Context, id int64) ([]*domain.Branch, error)
	GetUserBranchFunc   func(ctx context.Context, branchId int64) (*domain.Branch, error)
}

func (m *MockBranchServicePreload) GetUserBranches(ctx context.Context, id int64) ([]*domain.Branch, error) {
	if m.GetUserBranchesFunc != nil {
		return m.GetUserBranchesFunc(ctx, id)
	}
	return nil, errors.New("not implemented")
}

func (m *MockBranchServicePreload) GetUserBranch(ctx context.Context, branchId int64) (*domain.Branch, error) {
	if m.GetUserBranchFunc != nil {
		return m.GetUserBranchFunc(ctx, branchId)
	}
	return nil, errors.New("not implemented")
}

type MockPaymentService struct {
	GetServicePaymentsFunc func(ctx context.Context, id int64) ([]*domain.Payment, error)
}

func (m *MockPaymentService) GetServicePayments(ctx context.Context, id int64) ([]*domain.Payment, error) {
	if m.GetServicePaymentsFunc != nil {
		return m.GetServicePaymentsFunc(ctx, id)
	}
	return []*domain.Payment{}, nil
}

func TestPreloadHandler_GetPreloadData_Scenarios(t *testing.T) {
	scenarios := []struct {
		name           string
		branchIDParam  string
		mockServices   func(ctx context.Context, id int64) ([]*domain.Service, error)
		mockBranch     func(ctx context.Context, branchId int64) (*domain.Branch, error)
		mockPayments   func(ctx context.Context, id int64) ([]*domain.Payment, error)
		mockMenu       func(ctx context.Context, branch_id int64) ([]*domain.ServiceMenu, error)
		expectedStatus int
		assertBody     func(t *testing.T, bodyBytes []byte)
	}{
		{
			name:          "Success Preload Data",
			branchIDParam: "1",
			mockServices: func(ctx context.Context, id int64) ([]*domain.Service, error) {
				return []*domain.Service{{ID: 1, Name: "Cashier", Icon: "cash", Payments: []*domain.Payment{{ID: 1, ServiceID: 1, BranchID: 1, Name: "CASH"}}}}, nil
			},
			mockBranch: func(ctx context.Context, branchId int64) (*domain.Branch, error) {
				return &domain.Branch{ID: 1, Name: "Main Branch", Slug: "main-branch", CompanyName: "", Address: ""}, nil
			},
			mockPayments: func(ctx context.Context, id int64) ([]*domain.Payment, error) {
				return []*domain.Payment{{ID: 1, ServiceID: 1, BranchID: 1, Name: "CASH"}}, nil
			},
			mockMenu: func(ctx context.Context, branch_id int64) ([]*domain.ServiceMenu, error) {
				catID := int64(5)
				return []*domain.ServiceMenu{{ID: 1, ServiceId: 1, Name: "Nasi Goreng", Price: 25000, Description: "Enak", ImagePath: "", CategoryID: &catID}}, nil
			},
			expectedStatus: http.StatusOK,
			assertBody: func(t *testing.T, bodyBytes []byte) {
				var res map[string]interface{}
				if err := json.Unmarshal(bodyBytes, &res); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				if res["status"] != "success" {
					t.Errorf("expected status 'success', got %v", res["status"])
				}
				data, ok := res["data"].(map[string]interface{})
				if !ok {
					t.Fatalf("expected data object in response")
				}
				// Check branch
				branch, ok := data["branch"].(map[string]interface{})
				if !ok || branch == nil {
					t.Fatalf("expected branch data to be present")
				}
				if branch["branch_id"] != float64(1) {
					t.Errorf("expected branch_id 1, got %v", branch["branch_id"])
				}
				if branch["name"] != "Main Branch" {
					t.Errorf("expected branch name 'Main Branch', got %v", branch["name"])
				}
				// Check services
				services, ok := data["services"].([]interface{})
				if !ok || len(services) == 0 {
					t.Fatalf("expected services slice in response")
				}
				svc := services[0].(map[string]interface{})
				if svc["id"] != float64(1) {
					t.Errorf("expected service id 1, got %v", svc["id"])
				}
				if svc["service_name"] != "Cashier" {
					t.Errorf("expected service_name 'Cashier', got %v", svc["service_name"])
				}
				if svc["icon"] != "cash" {
					t.Errorf("expected icon 'cash', got %v", svc["icon"])
				}
				payments, ok := svc["payments"].([]interface{})
				if !ok || len(payments) == 0 {
					t.Fatalf("expected payments inside service to be present")
				}
				payment := payments[0].(map[string]interface{})
				if payment["name"] != "CASH" {
					t.Errorf("expected payment name 'CASH', got %v", payment["name"])
				}
				// Check menus
				menus, ok := data["menus"].([]interface{})
				if !ok || len(menus) == 0 {
					t.Fatalf("expected menus slice in response")
				}
				menu := menus[0].(map[string]interface{})
				if menu["id"] != float64(1) {
					t.Errorf("expected menu id 1, got %v", menu["id"])
				}
				if menu["service_id"] != float64(1) {
					t.Errorf("expected menu service_id 1, got %v", menu["service_id"])
				}
				if menu["name"] != "Nasi Goreng" {
					t.Errorf("expected menu name 'Nasi Goreng', got %v", menu["name"])
				}
				if menu["category_id"] == nil {
					t.Errorf("expected category_id in menu to be present")
				}
				if menu["category_id"] != float64(5) {
					t.Errorf("expected category_id to be 5, got %v", menu["category_id"])
				}
			},
		},
		{
			name:           "Invalid Branch ID",
			branchIDParam:  "abc",
			mockServices:   nil,
			mockBranch:     nil,
			mockPayments:   nil,
			mockMenu:       nil,
			expectedStatus: http.StatusBadRequest,
			assertBody: func(t *testing.T, bodyBytes []byte) {
				var res map[string]interface{}
				if err := json.Unmarshal(bodyBytes, &res); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				if res["error"] != "ID not valid" {
					t.Errorf("expected error 'ID not valid', got %v", res["error"])
				}
			},
		},
		{
			name:          "Internal Server Error - Services Fails",
			branchIDParam: "1",
			mockServices: func(ctx context.Context, id int64) ([]*domain.Service, error) {
				return nil, errors.New("service db error")
			},
			mockBranch: func(ctx context.Context, branchId int64) (*domain.Branch, error) {
				return &domain.Branch{ID: 1, Name: "Main Branch", Slug: "main-branch", CompanyName: "", Address: ""}, nil
			},
			mockPayments: func(ctx context.Context, id int64) ([]*domain.Payment, error) {
				return []*domain.Payment{}, nil
			},
			mockMenu:       nil,
			expectedStatus: http.StatusInternalServerError,
			assertBody: func(t *testing.T, bodyBytes []byte) {
				var res map[string]interface{}
				if err := json.Unmarshal(bodyBytes, &res); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				if res["error"] != "Internal server error" {
					t.Errorf("expected error 'Internal server error', got %v", res["error"])
				}
			},
		},
	}

	for _, tc := range scenarios {
		t.Run(tc.name, func(t *testing.T) {
			mockServiceType := &MockServiceTypeService{
				GetBranchServicesFunc:    tc.mockServices,
				GetBranchServiceMenuFunc: tc.mockMenu,
			}
			mockBranch := &MockBranchServicePreload{
						GetUserBranchFunc: tc.mockBranch,
					}
			mockPayment := &MockPaymentService{
				GetServicePaymentsFunc: tc.mockPayments,
			}

			h := handler.NewPreloadHandler(mockServiceType, mockBranch, mockPayment)

			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/v1/preload/{id}", h.GetPreloadData)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/preload/"+tc.branchIDParam, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			fmt.Printf("TEST [%s] -> Code: %d\n", tc.name, rec.Code)

			if rec.Code != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, rec.Code)
			}

			if tc.assertBody != nil {
				tc.assertBody(t, rec.Body.Bytes())
			}
		})
	}
}