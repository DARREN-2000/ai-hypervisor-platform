package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/DARREN-2000/ai-hypervisor-platform/internal/models"
)

type GPURepository struct {
	db *sql.DB
}

func NewGPURepository(db *sql.DB) *GPURepository {
	return &GPURepository{db: db}
}

func (r *GPURepository) Create(ctx context.Context, gpu *models.GPU) error {
	query := `
		INSERT INTO gpus (
			id, host_node_id, model, status, last_updated
		) VALUES ($1, $2, $3, $4, $5)
	`

	now := time.Now().UTC()
	if gpu.LastUpdated.IsZero() {
		gpu.LastUpdated = now
	}

	_, err := r.db.ExecContext(ctx, query,
		gpu.ID, gpu.HostNodeID, gpu.Model, string(gpu.Status), gpu.LastUpdated,
	)

	if err != nil {
		return fmt.Errorf("create gpu: %w", err)
	}
	return nil
}

func (r *GPURepository) Update(ctx context.Context, gpu *models.GPU) error {
	query := `
		UPDATE gpus SET
			host_node_id = $1, model = $2, status = $3, last_updated = $4
		WHERE id = $5
	`

	gpu.LastUpdated = time.Now().UTC()

	res, err := r.db.ExecContext(ctx, query,
		gpu.HostNodeID, gpu.Model, string(gpu.Status), gpu.LastUpdated,
		gpu.ID,
	)

	if err != nil {
		return fmt.Errorf("update gpu: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update gpu rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("gpu not found: %s", gpu.ID)
	}

	return nil
}

func (r *GPURepository) Get(ctx context.Context, gpuID string) (*models.GPU, error) {
	query := `
		SELECT
			id, host_node_id, model, status, last_updated
		FROM gpus WHERE id = $1
	`

	var gpu models.GPU

	err := r.db.QueryRowContext(ctx, query, gpuID).Scan(
		&gpu.ID, &gpu.HostNodeID, &gpu.Model, &gpu.Status, &gpu.LastUpdated,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("gpu not found: %s", gpuID)
		}
		return nil, fmt.Errorf("get gpu: %w", err)
	}

	return &gpu, nil
}

func (r *GPURepository) List(ctx context.Context, filters map[string]string) ([]*models.GPU, error) {
	query := `
		SELECT
			id, host_node_id, model, status, last_updated
		FROM gpus WHERE 1=1
	`

	args := []interface{}{}
	argID := 1

	if hostNodeID, ok := filters["host_node_id"]; ok {
		query += fmt.Sprintf(" AND host_node_id = $%d", argID)
		args = append(args, hostNodeID)
		argID++
	}

	if status, ok := filters["status"]; ok {
		query += fmt.Sprintf(" AND status = $%d", argID)
		args = append(args, status)
		// argID++
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list gpus: %w", err)
	}
	defer rows.Close()

	gpus := []*models.GPU{}
	for rows.Next() {
		var gpu models.GPU

		err := rows.Scan(
			&gpu.ID, &gpu.HostNodeID, &gpu.Model, &gpu.Status, &gpu.LastUpdated,
		)
		if err != nil {
			return nil, fmt.Errorf("scan gpu: %w", err)
		}

		gpus = append(gpus, &gpu)
	}

	return gpus, nil
}

func (r *GPURepository) Delete(ctx context.Context, gpuID string) error {
	query := `DELETE FROM gpus WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, gpuID)
	if err != nil {
		return fmt.Errorf("delete gpu: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete gpu rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("gpu not found: %s", gpuID)
	}

	return nil
}
