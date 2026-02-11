package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/firebird"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/nakagami/firebirdsql"
	"tallybird/internal/models"
)

type DB struct {
	conn  *sql.DB
	dbURL string
}

func New(dbURL string) (*DB, error) {
	conn, err := sql.Open("firebirdsql", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{conn: conn, dbURL: dbURL}, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) RunMigrations(migrationsPath string) error {
	m, err := migrate.New(
		"file://"+migrationsPath,
		"firebird://"+d.dbURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

func (d *DB) Add(req models.AddRequest) (*models.Tally, error) {
	eventDate := time.Now()
	if req.EventDate != nil {
		parsed, err := time.Parse("06-01-02 15:04:05", *req.EventDate)
		if err != nil {
			return nil, fmt.Errorf("invalid event date format: %w", err)
		}
		eventDate = parsed
	}

	var jsonData interface{}
	if req.JSON != nil {
		jsonData = *req.JSON
	}

	query := `
		INSERT INTO tally (eventdate, change, jsondata, topic)
		VALUES (?, ?, ?, ?)
		RETURNING id, createdate, eventdate, change, jsondata, topic
	`

	row := d.conn.QueryRow(query, eventDate, req.Value, jsonData, req.Topic)

	var tally models.Tally
	var jsonBytes []byte
	err := row.Scan(&tally.ID, &tally.CreateDate, &tally.EventDate, &tally.Change, &jsonBytes, &tally.Topic)
	if err != nil {
		return nil, fmt.Errorf("failed to insert tally: %w", err)
	}

	if len(jsonBytes) > 0 {
		str := string(jsonBytes)
		tally.JSONData = &str
	}

	return &tally, nil
}

func (d *DB) List(req models.ListRequest) ([]models.Tally, error) {
	query := `SELECT id, createdate, eventdate, change, jsondata, topic FROM tally WHERE 1=1`
	args := []interface{}{}

	if req.Topic != nil {
		query += " AND topic = ?"
		args = append(args, *req.Topic)
	}

	startDate, endDate, err := parseDateFilters(req.StartDate, req.EndDate, req.LastDays, req.LastHours)
	if err != nil {
		return nil, err
	}

	if startDate != nil {
		query += " AND eventdate >= ?"
		args = append(args, *startDate)
	}

	if endDate != nil {
		query += " AND eventdate <= ?"
		args = append(args, *endDate)
	}

	query += " ORDER BY eventdate DESC"

	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query tallies: %w", err)
	}
	defer rows.Close()

	var tallies []models.Tally
	for rows.Next() {
		var tally models.Tally
		var jsonBytes []byte
		err := rows.Scan(&tally.ID, &tally.CreateDate, &tally.EventDate, &tally.Change, &jsonBytes, &tally.Topic)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tally: %w", err)
		}

		if len(jsonBytes) > 0 {
			str := string(jsonBytes)
			tally.JSONData = &str
		}

		tallies = append(tallies, tally)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating tallies: %w", err)
	}

	return tallies, nil
}

func (d *DB) Show(ids []int64) ([]models.Tally, error) {
	if len(ids) == 0 {
		return []models.Tally{}, nil
	}

	query := `SELECT id, createdate, eventdate, change, jsondata, topic FROM tally WHERE id IN (`
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		if i > 0 {
			query += ","
		}
		query += "?"
		args[i] = id
	}
	query += ") ORDER BY id"

	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query tallies: %w", err)
	}
	defer rows.Close()

	var tallies []models.Tally
	for rows.Next() {
		var tally models.Tally
		var jsonBytes []byte
		err := rows.Scan(&tally.ID, &tally.CreateDate, &tally.EventDate, &tally.Change, &jsonBytes, &tally.Topic)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tally: %w", err)
		}

		if len(jsonBytes) > 0 {
			str := string(jsonBytes)
			tally.JSONData = &str
		}

		tallies = append(tallies, tally)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating tallies: %w", err)
	}

	return tallies, nil
}

func (d *DB) View(req models.ViewRequest) (*models.ViewResponse, error) {
	query := `SELECT COALESCE(SUM(change), 0) FROM tally WHERE topic = ?`
	args := []interface{}{req.Topic}

	startDate, endDate, err := parseDateFilters(req.StartDate, req.EndDate, req.LastDays, req.LastHours)
	if err != nil {
		return nil, err
	}

	if startDate != nil {
		query += " AND eventdate >= ?"
		args = append(args, *startDate)
	}

	if endDate != nil {
		query += " AND eventdate <= ?"
		args = append(args, *endDate)
	}

	var total int
	row := d.conn.QueryRow(query, args...)
	if err := row.Scan(&total); err != nil {
		return nil, fmt.Errorf("failed to calculate total: %w", err)
	}

	return &models.ViewResponse{
		Topic: req.Topic,
		Total: total,
	}, nil
}

func parseDateFilters(startDate, endDate *string, lastDays, lastHours *int) (*time.Time, *time.Time, error) {
	filterCount := 0
	if startDate != nil || endDate != nil {
		filterCount++
	}
	if lastDays != nil {
		filterCount++
	}
	if lastHours != nil {
		filterCount++
	}

	if filterCount > 1 {
		return nil, nil, fmt.Errorf("conflicting date filters: use only one of startdate/enddate, lastdays, or lasthours")
	}

	var sDate, eDate *time.Time

	if lastDays != nil {
		start := time.Now().AddDate(0, 0, -*lastDays)
		sDate = &start
	}

	if lastHours != nil {
		start := time.Now().Add(-time.Duration(*lastHours) * time.Hour)
		sDate = &start
	}

	if startDate != nil {
		parsed, err := time.Parse("060102", *startDate)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid start date format (expected YYMMDD): %w", err)
		}
		sDate = &parsed
	}

	if endDate != nil {
		parsed, err := time.Parse("060102", *endDate)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid end date format (expected YYMMDD): %w", err)
		}
		endOfDay := parsed.Add(24*time.Hour - time.Second)
		eDate = &endOfDay
	}

	return sDate, eDate, nil
}

func (d *DB) TruncateTestData() error {
	_, err := d.conn.Exec("DELETE FROM tally")
	return err
}
