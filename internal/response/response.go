package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/harry-sketch/students-api/internal/types"
)

func WriteJson(w http.ResponseWriter, status int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)

}

func GeneralError(err error) types.Response {
	return types.Response{
		Status: "Error",
		Error:  err.Error(),
	}
}

func ValidationError(errs validator.ValidationErrors) types.Response {
	var errorMsgs []string

	for _, err := range errs {

		switch err.ActualTag() {
		case "required":
			errorMsgs = append(errorMsgs, fmt.Sprintf("Field %s is required", err.Field()))

		default:
			errorMsgs = append(errorMsgs, "This filed is invalid")
		}
	}

	return types.Response{
		Status: "Error",
		Error:  strings.Join(errorMsgs, ","),
	}
}
