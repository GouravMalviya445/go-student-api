package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"

	"github.com/GouravMalviya445/students-api/internal/storage"
	"github.com/GouravMalviya445/students-api/internal/types"
	"github.com/GouravMalviya445/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

// create one student
func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info(
			"Create New Student",
			slog.String("Path", r.URL.Path),
			slog.String("Method", r.Method),
		)

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)
		defer r.Body.Close()
		// if user send empty body
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			return
		}

		// if user send bad json data
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// validate data
		if err = validator.New().Struct(student); err != nil {
			validateErr := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErr))
			return
		}

		// store student info in db
		id, err := storage.CreateStudent(
			student.Name,
			student.Email,
			student.Age,
		)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		slog.Info("User created successfully", slog.String("userId", fmt.Sprint(id)))

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": id})
	}
}

// get one student
func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info(
			"Get Student",
			slog.String("Path", r.URL.Path),
			slog.String("Method", r.Method),
		)

		// get the path value from request
		id := r.PathValue("id")
		parsedId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid student id")))
			return
		}

		student, err := storage.GetStudentById(parsedId)
		if err != nil {
			slog.Error("error getting student", slog.String("id", id))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, student)
	}
}

// get student list
func GetAll(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info(
			"Get all student",
			slog.String("Path", r.URL.Path),
			slog.String("Method", r.Method),
		)

		students, err := storage.GetAllStudent()
		if err != nil {
			slog.Error("error getting student list", slog.String("err", err.Error()))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}
		if students != nil {
			response.WriteJson(w, http.StatusOK, students)
		} else {
			response.WriteJson(w, http.StatusNotFound, response.GeneralError(fmt.Errorf("student doesn't registered yet")))
		}
	}
}

// delete one student
func DeleteById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info(
			"Delete one student",
			slog.String("Path", r.URL.Path),
			slog.String("Method", r.Method),
		)

		// get the path value from request
		id := r.PathValue("id")
		parsedId, err := strconv.ParseInt(id, 10, 64) // strNumber, 10(decimal), 64bit(large number)
		if err != nil {
			response.WriteJson(
				w,
				http.StatusBadRequest,
				response.GeneralError(fmt.Errorf("invalid student id")),
			)
			return
		}

		// delete a student
		if err = storage.DeleteStudentById(parsedId); err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, map[string]string{"message": "one student successfully deleted"})
	}
}

// update one student
func UpdateById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info(
			"Update student",
			slog.String("Path", r.URL.Path),
			slog.String("Method", r.Method),
		)
		defer r.Body.Close()

		// get the path value from url
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			response.WriteJson(
				w,
				http.StatusBadRequest,
				response.GeneralError(fmt.Errorf("invalid student id")),
			)
			return
		}

		// get the req body
		var student types.Student
		err = json.NewDecoder(r.Body).Decode(&student)
		if err != nil {
			if errors.Is(err, io.EOF) {
				response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			} else {
				response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			}
			return
		}

		// validate the body
		err = validator.New().Struct(student)
		if err != nil {
			validationErr := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validationErr))
			return
		}

		updatedStudent, err := storage.UpdateStudentById(id, student.Name, student.Email, student.Age)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, updatedStudent)
	}
}

func ServeHome() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file, err := os.Open("./static/index.html")
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		data, err := io.ReadAll(file)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		w.Write(data)
	}
}
