package utils

type CustomError struct {
	Code    int
	Message string
}

func (e CustomError) Error() string {
	return e.Message
}

const (
	ErrPhoneNumberAlreadyRegistered = "Phone Number already registered"
	ErrPhoneNumberAndPINNotMatch    = "Phone Number and PIN doesn't match."
	ErrInvalidRequest               = "Invalid request data"
	ErrInternalServer               = "Internal server error"
	ErrUnauthorized                 = "Unauthorized"
	ErrNotFound                     = "Not found"
	ErrBalanceNotEnough             = "Balance is not enough"
)

var ErrorCodeMap = map[string]int{
	ErrPhoneNumberAlreadyRegistered: 409, // Conflict
	ErrPhoneNumberAndPINNotMatch:    401, // Unauthorized
	ErrInvalidRequest:               400, // Bad Request
	ErrInternalServer:               500, // Internal Server Error
	ErrUnauthorized:                 401, // Unauthorized
	ErrNotFound:                     404, // Not Found
	ErrBalanceNotEnough:             400, // Bad Request
}

func NewCustomError(message string, code int) CustomError {
	return CustomError{
		Code:    code,
		Message: message,
	}
}

func GetStatusCode(message string) int {
	if code, exists := ErrorCodeMap[message]; exists {
		return code
	}
	return 500
}
