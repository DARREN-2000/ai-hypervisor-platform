package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DARREN-2000/ai-hypervisor-platform/internal/models"
)

type VMRepository struct {
	db *sql.DB
}

func NewVMRepository(db *sql.DB) *VMRepository {
	return &VMRepository{db: db}
}

func (r *VMRepository) Create(ctx context.Context, vm *models.VirtualMachine) error {
	query := `
		INSERT INTO vms (
			id, name, namespace, flavor_name, flavor_cpu, flavor_memory, flavor_disk_size,
			image_id, state, host_node_id, metadata, created_at, updated_at, last_status_check
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	metadataJSON, _ := json.Marshal(vm.Metadata)

	now := time.Now().UTC()
	if vm.CreatedAt.IsZero() {
		vm.CreatedAt = now
	}
	vm.UpdatedAt = now
	vm.LastStatusCheck = now

	var hostNodeID interface{}
	if vm.HostNodeID != "" {
		hostNodeID = vm.HostNodeID
	}

	_, err := r.db.ExecContext(ctx, query,
		vm.ID, vm.Name, vm.Namespace, vm.Flavor.Name, vm.Flavor.CPU, vm.Flavor.Memory, vm.Flavor.DiskSize,
		vm.Image.ID, string(vm.State), hostNodeID, metadataJSON, vm.CreatedAt, vm.UpdatedAt, vm.LastStatusCheck,
	)

	if err != nil {
		return fmt.Errorf("create vm: %w", err)
	}
	return nil
}

func (r *VMRepository) Update(ctx context.Context, vm *models.VirtualMachine) error {
	query := `
		UPDATE vms SET
			name = $1, namespace = $2, flavor_name = $3, flavor_cpu = $4, flavor_memory = $5,
			flavor_disk_size = $6, image_id = $7, state = $8, host_node_id = $9, metadata = $10,
			updated_at = $11, started_at = $12, terminated_at = $13, last_status_check = $14,
			error_message = $15
		WHERE id = $16
	`

	metadataJSON, _ := json.Marshal(vm.Metadata)
	vm.UpdatedAt = time.Now().UTC()

	var hostNodeID interface{}
	if vm.HostNodeID != "" {
		hostNodeID = vm.HostNodeID
	}

	var errorMessage interface{}
	if vm.ErrorMessage != "" {
		errorMessage = vm.ErrorMessage
	}

	res, err := r.db.ExecContext(ctx, query,
		vm.Name, vm.Namespace, vm.Flavor.Name, vm.Flavor.CPU, vm.Flavor.Memory,
		vm.Flavor.DiskSize, vm.Image.ID, string(vm.State), hostNodeID, metadataJSON,
		vm.UpdatedAt, vm.StartedAt, vm.TerminatedAt, vm.LastStatusCheck, errorMessage,
		vm.ID,
	)

	if err != nil {
		return fmt.Errorf("update vm: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update vm rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("vm not found: %s", vm.ID)
	}

	return nil
}

func (r *VMRepository) Get(ctx context.Context, vmID string) (*models.VirtualMachine, error) {
	query := `
		SELECT
			id, name, namespace, flavor_name, flavor_cpu, flavor_memory, flavor_disk_size,
			image_id, state, host_node_id, metadata, created_at, updated_at,
			started_at, terminated_at, last_status_check, error_message
		FROM vms WHERE id = $1
	`

	var vm models.VirtualMachine
	var metadataJSON []byte
	var hostNodeID sql.NullString
	var errorMessage sql.NullString

	err := r.db.QueryRowContext(ctx, query, vmID).Scan(
		&vm.ID, &vm.Name, &vm.Namespace, &vm.Flavor.Name, &vm.Flavor.CPU, &vm.Flavor.Memory, &vm.Flavor.DiskSize,
		&vm.Image.ID, &vm.State, &hostNodeID, &metadataJSON, &vm.CreatedAt, &vm.UpdatedAt,
		&vm.StartedAt, &vm.TerminatedAt, &vm.LastStatusCheck, &errorMessage,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("vm not found: %s", vmID)
		}
		return nil, fmt.Errorf("get vm: %w", err)
	}

	if hostNodeID.Valid {
		vm.HostNodeID = hostNodeID.String
	}
	if errorMessage.Valid {
		vm.ErrorMessage = errorMessage.String
	}

	if len(metadataJSON) > 0 {
		_ = json.Unmarshal(metadataJSON, &vm.Metadata)
	}

	return &vm, nil
}

func (r *VMRepository) List(ctx context.Context, filters map[string]string) ([]*models.VirtualMachine, error) {
	query := `
		SELECT
			id, name, namespace, flavor_name, flavor_cpu, flavor_memory, flavor_disk_size,
			image_id, state, host_node_id, metadata, created_at, updated_at,
			started_at, terminated_at, last_status_check, error_message
		FROM vms WHERE 1=1
	`

	args := []interface{}{}
	argID := 1

	if namespace, ok := filters["namespace"]; ok {
		query += fmt.Sprintf(" AND namespace = $%d", argID)
		args = append(args, namespace)
		argID++
	}

	if state, ok := filters["state"]; ok {
		query += fmt.Sprintf(" AND state = $%d", argID)
		args = append(args, state)
		argID++
	}

	if nodeID, ok := filters["host_node_id"]; ok {
		query += fmt.Sprintf(" AND host_node_id = $%d", argID)
		args = append(args, nodeID)
		// argID++
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list vms: %w", err)
	}
	defer rows.Close()

	vms := []*models.VirtualMachine{}
	for rows.Next() {
		var vm models.VirtualMachine
		var metadataJSON []byte
		var hostNodeID sql.NullString
		var errorMessage sql.NullString

		err := rows.Scan(
			&vm.ID, &vm.Name, &vm.Namespace, &vm.Flavor.Name, &vm.Flavor.CPU, &vm.Flavor.Memory, &vm.Flavor.DiskSize,
			&vm.Image.ID, &vm.State, &hostNodeID, &metadataJSON, &vm.CreatedAt, &vm.UpdatedAt,
			&vm.StartedAt, &vm.TerminatedAt, &vm.LastStatusCheck, &errorMessage,
		)
		if err != nil {
			return nil, fmt.Errorf("scan vm: %w", err)
		}

		if hostNodeID.Valid {
			vm.HostNodeID = hostNodeID.String
		}
		if errorMessage.Valid {
			vm.ErrorMessage = errorMessage.String
		}

		if len(metadataJSON) > 0 {
			_ = json.Unmarshal(metadataJSON, &vm.Metadata)
		}

		vms = append(vms, &vm)
	}

	return vms, nil
}

func (r *VMRepository) Delete(ctx context.Context, vmID string) error {
	query := `DELETE FROM vms WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, vmID)
	if err != nil {
		return fmt.Errorf("delete vm: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete vm rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("vm not found: %s", vmID)
	}

	return nil
}

func (r *VMRepository) UpdateState(ctx context.Context, vmID string, state models.VMState) error {
	query := `UPDATE vms SET state = $1, updated_at = $2, last_status_check = $2 WHERE id = $3`
	res, err := r.db.ExecContext(ctx, query, string(state), time.Now().UTC(), vmID)
	if err != nil {
		return fmt.Errorf("update vm state: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update vm state rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("vm not found: %s", vmID)
	}

	return nil
}
