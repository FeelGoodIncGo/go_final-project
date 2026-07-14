package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func (s *SchedulerDB) AddTask(ctx context.Context, task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := s.db.ExecContext(ctx, query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *SchedulerDB) Tasks(ctx context.Context, limit int, search string) ([]*Task, error) {
	var (
		rows *sql.Rows
		err  error
	)

	if search != "" {
		if date, ok := parseSearchDate(search); ok {
			rows, err = s.db.Query(`
				SELECT id, date, title, comment, repeat
				FROM scheduler
				WHERE date = ?
				ORDER BY date
				LIMIT ?
			`, date, limit)
		} else {
			search = "%" + search + "%"
			rows, err = s.db.Query(`
				SELECT id, date, title, comment, repeat
				FROM scheduler
				WHERE title LIKE ? OR comment LIKE ?
				ORDER BY date
				LIMIT ?
			`, search, search, limit)
		}
	} else {
		rows, err = s.db.Query(`
			SELECT id, date, title, comment, repeat
			FROM scheduler
			ORDER BY date
			LIMIT ?
		`, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*Task, 0)
	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}
	return tasks, rows.Err()
}

func parseSearchDate(search string) (string, bool) {
	date, err := time.Parse("02.01.2006", search)
	if err != nil {
		return "", false
	}

	return date.Format("20060102"), true
}

func (s *SchedulerDB) GetTask(ctx context.Context, id int64) (*Task, error) {
	if id == 0 {
		return nil, fmt.Errorf("не указан идентификатор задачи")
	}

	var task Task
	err := s.db.QueryRowContext(ctx, `
		SELECT id, date, title, comment, repeat
		FROM scheduler
		WHERE id = ?
	`, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &task, nil
}

func (s *SchedulerDB) UpdateDate(ctx context.Context, next string, id int64) error {
	res, err := s.db.ExecContext(ctx, `UPDATE scheduler SET date = ? WHERE id = ?`, next, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}

func (s *SchedulerDB) UpdateTask(ctx context.Context, task *Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := s.db.ExecContext(ctx, query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}

func (s *SchedulerDB) DeleteTask(ctx context.Context, id int64) error {
	if id == 0 {
		return fmt.Errorf("не указан идентификатор задачи")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows
	}
	return nil
}
