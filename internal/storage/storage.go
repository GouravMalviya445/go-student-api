package storage

import "github.com/GouravMalviya445/students-api/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (types.Student, error)
	GetAllStudent() ([]types.Student, error)
	DeleteStudentById(id int64) error
}
