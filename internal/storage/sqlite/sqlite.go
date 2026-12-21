package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/harry-sketch/students-api/internal/config"
	"github.com/harry-sketch/students-api/internal/types"
	_ "github.com/mattn/go-sqlite3"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg config.Config) (*Sqlite, error) {

	db, err := sql.Open("sqlite3", cfg.StoragePath)

	if err != nil {
		return nil, err
	}

	_, error := db.Exec(`CREATE TABLE IF NOT EXISTS students (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT,
			email TEXT,
			age INTEGER
	)`)

	if error != nil {
		return nil, error
	}

	return &Sqlite{
		Db: db,
	}, nil

}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {

	stmt, err := s.Db.Prepare("INSERT INTO students(name, email, age) VALUES (?, ?, ?)")

	if err != nil {
		return 0, err
	}

	defer stmt.Close()

	result, resErr := stmt.Exec(name, email, age)

	if resErr != nil {
		return 0, resErr
	}

	id, lastInsertedErr := result.LastInsertId()

	if lastInsertedErr != nil {

		return 0, lastInsertedErr
	}

	return id, nil

}

func (s *Sqlite) GetStudentById(id int64) (types.Student, error) {

	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students WHERE id = ? LIMIT 1")

	if err != nil {
		return types.Student{}, err
	}

	defer stmt.Close()

	var student types.Student

	rowError := stmt.QueryRow(id).Scan(&student.ID, &student.Name, &student.Email, &student.Age)

	if rowError != nil {
		if rowError == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("No rows found with id %s", fmt.Sprint(id))
		}

		return types.Student{}, rowError
	}

	return student, nil

}

func (s *Sqlite) GetStudents() ([]types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students")

	if err != nil {
		return nil, err
	}

	defer stmt.Close()

	rows, rowsErr := stmt.Query()

	if rowsErr != nil {
		return nil, rowsErr
	}

	defer rows.Close()

	var students []types.Student

	for rows.Next() {
		var student types.Student

		err := rows.Scan(&student.ID, &student.Name, &student.Email, &student.Age)

		if err != nil {
			return nil, err
		}

		students = append(students, student)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return students, nil

}
