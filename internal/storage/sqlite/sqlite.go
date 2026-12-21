package sqlite

import (
	"database/sql"

	"github.com/harry-sketch/students-api/internal/config"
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
