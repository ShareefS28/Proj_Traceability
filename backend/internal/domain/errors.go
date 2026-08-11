package domain

import (
	"fmt"
	"net/http"
)

type AppError struct {
	HTTPStatus int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(httpStatus, table, detail int, message string) *AppError {
	return &AppError{
		HTTPStatus: httpStatus,
		Code:       fmt.Sprintf("%03d%03d%03d", httpStatus, table, detail),
		Message:    message,
	}
}

// Table constants
const (
	TableCommon     = 0
	TableUser       = 1
	TableSession    = 2
	TableRole       = 3
	TablePermission = 4
)

// Common / system errors (not tied to a specific entity)
var (
	ErrInvalidID         = NewAppError(http.StatusBadRequest, TableCommon, 1, "invalid id")
	ErrMissingQueryParam = NewAppError(http.StatusBadRequest, TableCommon, 2, "required query parameters missing")
	ErrInternal          = NewAppError(http.StatusInternalServerError, TableCommon, 1, "internal error")
)

// User errors
var (
	ErrInvalidCredentials = NewAppError(http.StatusUnauthorized, TableUser, 1, "invalid email or password")
	ErrUserNotFound       = NewAppError(http.StatusNotFound, TableUser, 2, "user not found")
	ErrUserAlreadyExists  = NewAppError(http.StatusConflict, TableUser, 3, "user already exists")
	ErrTokenMissing       = NewAppError(http.StatusUnauthorized, TableUser, 4, "missing or invalid token")
	ErrTokenInvalid       = NewAppError(http.StatusUnauthorized, TableUser, 5, "token is invalid or expired")
	ErrForbidden          = NewAppError(http.StatusForbidden, TableUser, 6, "insufficient permissions")
	ErrBadRequest         = NewAppError(http.StatusBadRequest, TableUser, 7, "invalid request body")
)

// Session errors
var (
	ErrSessionLimitReached = NewAppError(http.StatusForbidden, TableSession, 1, "maximum 5 active sessions reached")
	ErrSessionExpired      = NewAppError(http.StatusUnauthorized, TableSession, 2, "session expired")
	ErrSessionIPMismatch   = NewAppError(http.StatusUnauthorized, TableSession, 3, "session IP address mismatch")
	ErrSessionNotFound     = NewAppError(http.StatusUnauthorized, TableSession, 4, "session not found")
)

// Role errors
var (
	ErrRoleNotFound      = NewAppError(http.StatusNotFound, TableRole, 1, "role not found")
	ErrRoleAlreadyExists = NewAppError(http.StatusConflict, TableRole, 2, "role already exists")
	ErrRoleInUse         = NewAppError(http.StatusConflict, TableRole, 3, "role is assigned to users and cannot be deleted")
)

const (
	TableFarmer      = 5
	TableFarm        = 6
	TableVendor      = 7
	TableFactory     = 8
	TableApproval    = 9
	TableCountry     = 10
	TableProvince    = 11
	TableDistrict    = 12
	TableSubdistrict = 13
)

var (
	ErrFarmerNotFound       = NewAppError(http.StatusNotFound, TableFarmer, 1, "farmer not found")
	ErrFarmerAlreadyExists  = NewAppError(http.StatusConflict, TableFarmer, 2, "farmer with this citizen ID already exists")
	ErrInvalidFarmerRequest = NewAppError(http.StatusBadRequest, TableFarmer, 1, "invalid farmer request body")

	ErrFarmNotFound            = NewAppError(http.StatusNotFound, TableFarm, 1, "farm not found")
	ErrFarmGIDExists           = NewAppError(http.StatusConflict, TableFarm, 2, "farm with this GID already exists")
	ErrInvalidTransition       = NewAppError(http.StatusBadRequest, TableFarm, 3, "invalid status transition")
	ErrInvalidFarmRequest      = NewAppError(http.StatusBadRequest, TableFarm, 1, "invalid farm request body")
	ErrInvalidFarmID           = NewAppError(http.StatusBadRequest, TableFarm, 4, "invalid farm id")
	ErrInvalidFarmStatusReq    = NewAppError(http.StatusBadRequest, TableFarm, 5, "invalid status change request")
	ErrInvalidFarmEventReq     = NewAppError(http.StatusBadRequest, TableFarm, 6, "invalid farm event request")

	ErrVendorNotFound       = NewAppError(http.StatusNotFound, TableVendor, 1, "vendor not found")
	ErrVendorCodeExists     = NewAppError(http.StatusConflict, TableVendor, 2, "vendor with this code already exists")
	ErrInvalidVendorRequest = NewAppError(http.StatusBadRequest, TableVendor, 1, "invalid vendor request body")

	ErrFactoryNotFound       = NewAppError(http.StatusNotFound, TableFactory, 1, "factory not found")
	ErrFactoryCodeExists     = NewAppError(http.StatusConflict, TableFactory, 2, "factory with this code already exists")
	ErrInvalidFactoryRequest = NewAppError(http.StatusBadRequest, TableFactory, 1, "invalid factory request body")

	ErrApprovalNotFound       = NewAppError(http.StatusNotFound, TableApproval, 1, "approval request not found")
	ErrApprovalNotPending     = NewAppError(http.StatusConflict, TableApproval, 2, "approval request is not pending")
	ErrInvalidAction          = NewAppError(http.StatusBadRequest, TableApproval, 3, "invalid approval action")
	ErrInvalidApprovalID      = NewAppError(http.StatusBadRequest, TableApproval, 4, "invalid approval id")
	ErrInvalidApprovalRequest = NewAppError(http.StatusBadRequest, TableApproval, 5, "invalid approval review request")
)

// Geography (countries / provinces / districts / subdistricts) errors
var (
	ErrCountryNotFound     = NewAppError(http.StatusNotFound, TableCountry, 1, "country not found")
	ErrProvinceNotFound    = NewAppError(http.StatusNotFound, TableProvince, 1, "province not found")
	ErrDistrictNotFound    = NewAppError(http.StatusNotFound, TableDistrict, 1, "district not found")
	ErrSubdistrictNotFound = NewAppError(http.StatusNotFound, TableSubdistrict, 1, "subdistrict not found")
)
