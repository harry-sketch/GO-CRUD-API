package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/harry-sketch/students-api/internal/response"
	"github.com/harry-sketch/students-api/internal/types"
)

func New(storage types.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			if err := response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body"))); err != nil {
				slog.Error("Error in creating student")
				return

			}
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		if err := validator.New().Struct(student); err != nil {
			validateError := err.(validator.ValidationErrors)

			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateError))
			return
		}

		id, err := types.Storage.CreateStudent(storage, student.Name, student.Email, student.Age)

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		slog.Info("User created successfully", slog.String("UserId", fmt.Sprint(id)))

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": id})

	}
}
