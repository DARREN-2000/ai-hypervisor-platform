package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DARREN-2000/ai-hypervisor-platform/internal/models"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, task *models.Task) error {
	query := `
		INSERT INTO tasks (
			id, type, status, vm_id, vm_name, vm_namespace, payload, result,
			error_message, retry_count, max_retries, created_at, updated_at, completed_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	payloadJSON, _ := json.Marshal(task.Payload)
	resultJSON, _ := json.Marshal(task.Result)

	now := time.Now().UTC()
	if task.CreatedAt.IsZero() {
		task.CreatedAt = now
	}
	task.UpdatedAt = now

	var vmID, vmName, vmNamespace interface{}
	if task.VMRef != nil {
		vmID = task.VMRef.ID
		vmName = task.VMRef.Name
		vmNamespace = task.VMRef.Namespace
	}

	_, err := r.db.ExecContext(ctx, query,
		task.ID, string(task.Type), string(task.Status),
		vmID, vmName, vmNamespace, payloadJSON, resultJSON,
		task.ErrorMessage, task.RetryCount, task.MaxRetries,
		task.CreatedAt, task.UpdatedAt, task.CompletedAt,
	)

	if err != nil {
		return fmt.Errorf("create task: %w", err)
	}
	return nil
}

func (r *TaskRepository) Update(ctx context.Context, task *models.Task) error {
	query := `
		UPDATE tasks SET
			status = $1, payload = $2, result = $3, error_message = $4,
			retry_count = $5, updated_at = $6, completed_at = $7
		WHERE id = $8
	`

	payloadJSON, _ := json.Marshal(task.Payload)
	resultJSON, _ := json.Marshal(task.Result)
	task.UpdatedAt = time.Now().UTC()

	res, err := r.db.ExecContext(ctx, query,
		string(task.Status), payloadJSON, resultJSON, task.ErrorMessage,
		task.RetryCount, task.UpdatedAt, task.CompletedAt,
		task.ID,
	)

	if err != nil {
		return fmt.Errorf("update task: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update task rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("task not found: %s", task.ID)
	}

	return nil
}

func (r *TaskRepository) Get(ctx context.Context, taskID string) (*models.Task, error) {
	query := `
		SELECT
			id, type, status, vm_id, vm_name, vm_namespace, payload, result,
			error_message, retry_count, max_retries, created_at, updated_at, completed_at
		FROM tasks WHERE id = $1
	`

	var task models.Task
	var vmID, vmName, vmNamespace sql.NullString
	var payloadJSON, resultJSON []byte
	var errorMessage sql.NullString

	err := r.db.QueryRowContext(ctx, query, taskID).Scan(
		&task.ID, &task.Type, &task.Status,
		&vmID, &vmName, &vmNamespace, &payloadJSON, &resultJSON,
		&errorMessage, &task.RetryCount, &task.MaxRetries,
		&task.CreatedAt, &task.UpdatedAt, &task.CompletedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found: %s", taskID)
		}
		return nil, fmt.Errorf("get task: %w", err)
	}

	if vmID.Valid || vmName.Valid || vmNamespace.Valid {
		task.VMRef = &models.VMRef{
			ID:        vmID.String,
			Name:      vmName.String,
			Namespace: vmNamespace.String,
		}
	}

	if errorMessage.Valid {
		task.ErrorMessage = errorMessage.String
	}

	if len(payloadJSON) > 0 {
		_ = json.Unmarshal(payloadJSON, &task.Payload)
	}
	if len(resultJSON) > 0 {
		_ = json.Unmarshal(resultJSON, &task.Result)
	}

	return &task, nil
}

func (r *TaskRepository) List(ctx context.Context, filters map[string]string) ([]*models.Task, error) {
	query := `
		SELECT
			id, type, status, vm_id, vm_name, vm_namespace, payload, result,
			error_message, retry_count, max_retries, created_at, updated_at, completed_at
		FROM tasks WHERE 1=1
	`

	args := []interface{}{}
	argID := 1

	if status, ok := filters["status"]; ok {
		query += fmt.Sprintf(" AND status = $%d", argID)
		args = append(args, status)
		argID++
	}

	if vmID, ok := filters["vm_id"]; ok {
		query += fmt.Sprintf(" AND vm_id = $%d", argID)
		args = append(args, vmID)
		argID++
	}

	if taskType, ok := filters["type"]; ok {
		query += fmt.Sprintf(" AND type = $%d", argID)
		args = append(args, taskType)
		// argID++
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	tasks := []*models.Task{}
	for rows.Next() {
		var task models.Task
		var vmID, vmName, vmNamespace sql.NullString
		var payloadJSON, resultJSON []byte
		var errorMessage sql.NullString

		err := rows.Scan(
			&task.ID, &task.Type, &task.Status,
			&vmID, &vmName, &vmNamespace, &payloadJSON, &resultJSON,
			&errorMessage, &task.RetryCount, &task.MaxRetries,
			&task.CreatedAt, &task.UpdatedAt, &task.CompletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}

		if vmID.Valid || vmName.Valid || vmNamespace.Valid {
			task.VMRef = &models.VMRef{
				ID:        vmID.String,
				Name:      vmName.String,
				Namespace: vmNamespace.String,
			}
		}

		if errorMessage.Valid {
			task.ErrorMessage = errorMessage.String
		}

		if len(payloadJSON) > 0 {
			_ = json.Unmarshal(payloadJSON, &task.Payload)
		}
		if len(resultJSON) > 0 {
			_ = json.Unmarshal(resultJSON, &task.Result)
		}

		tasks = append(tasks, &task)
	}

	return tasks, nil
}

func (r *TaskRepository) Delete(ctx context.Context, taskID string) error {
	query := `DELETE FROM tasks WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, taskID)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete task rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("task not found: %s", taskID)
	}

	return nil
}
