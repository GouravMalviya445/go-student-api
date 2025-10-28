package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/GouravMalviya445/students-api/internal/config"
	"github.com/GouravMalviya445/students-api/internal/types"
	_ "github.com/mattn/go-sqlite3"
)

type Sqlite struct {
	Db *sql.DB
}

// implement CreateStudent
func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {
	stmt, err := s.Db.Prepare("INSERT INTO students (email, name, age) VALUES (?, ?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(email, name, age)
	if err != nil {
		return 0, err
	}

	lastId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return lastId, nil
}

// implement GetStudentById
func (s *Sqlite) GetStudentById(id int64) (types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, email, name, age FROM students WHERE id = ? LIMIT 1;")
	if err != nil {
		return types.Student{}, err
	}
	defer stmt.Close()
	row := stmt.QueryRow(id)

	var student types.Student
	// scan all the fields that you want and make sure the sequence must be same as you database
	err = row.Scan(&student.Id, &student.Email, &student.Name, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %d", id)
		}
		return types.Student{}, fmt.Errorf("query error: %w", err)
	}

	return student, nil
}

// implement GetAllStudent
func (s *Sqlite) GetAllStudent() ([]types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students")
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []types.Student
	for rows.Next() {
		var student types.Student

		err = rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return nil, err
		}

		students = append(students, student)
	}

	return students, nil
}

// implement DeleteStudentById
func (s *Sqlite) DeleteStudentById(id int64) error {
	stmt, err := s.Db.Prepare("SELECT id FROM students WHERE id = ? LIMIT 1;")
	if err != nil {
		return err
	}
	defer stmt.Close()

	// first check: is student with provided id is belong to db or not
	row := stmt.QueryRow(id)

	var userId int64
	err = row.Scan(&userId)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("no student with id %d", id)
		}
		return err
	}

	// execute delete query
	fmt.Println(userId)
	_, err = s.Db.Exec("DELETE FROM students WHERE id = ?", userId)
	fmt.Println(err)
	if err != nil {
		return nil
	}

	return nil
}

// implement UpdateStudentById
func (s *Sqlite) UpdateStudentById(id int64, newName string, newEmail string, newAge int) (types.Student, error) {
	stmt, err := s.Db.Prepare("UPDATE students SET name=?, email=?, age=? WHERE id=?;")
	if err != nil {
		return types.Student{}, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(newName, newEmail, newAge, id)
	if err != nil {
		return types.Student{}, err
	}

	_, err = result.RowsAffected()
	if err != nil {
		return types.Student{}, err
	}

	// query the updated student
	row := s.Db.QueryRow("SELECT id, name, email, age FROM students WHERE id = ?;", id)
	var student types.Student

	err = row.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student with id %d", id)
		}
		return types.Student{}, err
	}

	return student, nil
}

// initialize table in sqlite db
func New(cfg *config.Config) (*Sqlite, error) {
	db, err := sql.Open("sqlite3", cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email TEXT NOT NULL,
	name TEXT,
	age INTEGER
	)`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{
		Db: db,
	}, nil
}
