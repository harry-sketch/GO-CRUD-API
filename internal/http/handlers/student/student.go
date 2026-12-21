package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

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

func GetByid(storage types.Storage) http.HandlerFunc {

	return func(w http.ResponseWriter, v *http.Request) {

		id := v.PathValue("id")

		intId, err := strconv.ParseInt(id, 10, 64)

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, err)
			return
		}

		student, err := types.Storage.GetStudentById(storage, intId)

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		slog.Info("Students Details", slog.String("id", id))

		response.WriteJson(w, http.StatusOK, student)

	}
}

func GetList(storage types.Storage) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		students, err := types.Storage.GetStudents(storage)

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return

		}

		response.WriteJson(w, http.StatusOK, students)
	}
}
