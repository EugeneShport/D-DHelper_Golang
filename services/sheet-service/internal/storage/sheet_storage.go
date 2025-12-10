package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sheet-service/pkg/models"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type MonsterStorage struct {
	db *sql.DB
}

type SheetService struct {
	Monsters MonsterRepository
}

func ConnectPostgres(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return db, nil
}

func NewMonsterStorage(db *sql.DB) *MonsterStorage {
	return &MonsterStorage{db: db}
}

var (
	ErrNotFound = errors.New("monster not found")
)

func (s *MonsterStorage) Create(ctx context.Context, m *models.Monster) (string, error) {
	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO monsters (
			id, name, max_hp, ac,
			str, dex, con, int, wis, cha,
			experience,
			description, created_by, status,
			created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
	`

	_, err := s.db.ExecContext(
		ctx,
		query,
		id,
		m.Name, m.MaxHP, m.AC,
		m.Str, m.Dex, m.Con, m.Int, m.Wis, m.Cha,
		m.Experience,
		m.Description, m.CreatedBy, m.Status,
		now, now,
	)

	if err != nil {
		return "", err
	}

	return id, nil
}

func (s *MonsterStorage) GetByID(ctx context.Context, id string) (*models.Monster, error) {
	query := `
		SELECT
			id, name, max_hp, ac,
			str, dex, con, int, wis, cha,
			experience,
			description, created_by, status,
			created_at, updated_at
		FROM monsters
		WHERE id = $1
	`

	var m models.Monster
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&m.ID, &m.Name, &m.MaxHP, &m.AC,
		&m.Str, &m.Dex, &m.Con, &m.Int, &m.Wis, &m.Cha,
		&m.Experience,
		&m.Description, &m.CreatedBy, &m.Status,
		&m.CreatedAt, &m.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &m, nil
}

func (s *MonsterStorage) GetAll(ctx context.Context, userID uuid.UUID) ([]*models.Monster, error) {
	query := `
        SELECT
            id, name, max_hp, ac,
            str, dex, con, int, wis, cha,
            experience,
            description, created_by, status,
            created_at, updated_at
        FROM monsters
        WHERE status = 'public' 
           OR created_by = $1
        ORDER BY (created_by = $1) DESC, created_at DESC
    `

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var monsters []*models.Monster

	for rows.Next() {
		var m models.Monster
		err := rows.Scan(
			&m.ID, &m.Name, &m.MaxHP, &m.AC,
			&m.Str, &m.Dex, &m.Con, &m.Int, &m.Wis, &m.Cha,
			&m.Experience,
			&m.Description, &m.CreatedBy, &m.Status,
			&m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		monsters = append(monsters, &m)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return monsters, nil
}

func (s *MonsterStorage) Update(ctx context.Context, id string, update map[string]interface{}) error {
	if len(update) == 0 {
		return nil
	}

	columns := make([]string, 0, len(update))
	params := make([]interface{}, 0, len(update)+1)
	i := 1
	for col, val := range update {
		columns = append(columns, fmt.Sprintf("%s = $%d", col, i))
		params = append(params, val)
		i++
	}

	columns = append(columns, "updated_at = NOW()")

	query := fmt.Sprintf("UPDATE monsters SET %s WHERE id = $%d", strings.Join(columns, ", "), i)
	params = append(params, id)

	_, err := s.db.ExecContext(ctx, query, params...)
	return err
}

func (s *MonsterStorage) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM monsters WHERE id = $1`

	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}

	return nil
}
