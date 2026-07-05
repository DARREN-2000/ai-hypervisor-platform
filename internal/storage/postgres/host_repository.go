package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DARREN-2000/ai-hypervisor-platform/internal/models"
)

type HostRepository struct {
	db *sql.DB
}

func NewHostRepository(db *sql.DB) *HostRepository {
	return &HostRepository{db: db}
}

func (r *HostRepository) Create(ctx context.Context, host *models.HostNode) error {
	query := `
		INSERT INTO host_nodes (
			id, name, status, capacity_cpu, capacity_memory, capacity_disk_size, capacity_gpu_slots,
			allocated_cpu, allocated_memory, allocated_disk_size, allocated_gpu_slots, allocated_vms,
			metadata, last_heartbeat, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	metadataJSON, _ := json.Marshal(host.Metadata)

	now := time.Now().UTC()
	if host.CreatedAt.IsZero() {
		host.CreatedAt = now
	}
	if host.LastHeartbeat.IsZero() {
		host.LastHeartbeat = now
	}

	_, err := r.db.ExecContext(ctx, query,
		host.ID, host.Name, string(host.Status),
		host.Capacity.CPU, host.Capacity.Memory, host.Capacity.DiskGB, host.Capacity.GPUSlots,
		host.AllocatedResources.CPU, host.AllocatedResources.Memory, host.AllocatedResources.DiskGB,
		host.AllocatedResources.GPUSlots, host.AllocatedResources.VMs,
		metadataJSON, host.LastHeartbeat, host.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("create host: %w", err)
	}
	return nil
}

func (r *HostRepository) Update(ctx context.Context, host *models.HostNode) error {
	query := `
		UPDATE host_nodes SET
			name = $1, status = $2, capacity_cpu = $3, capacity_memory = $4, capacity_disk_size = $5,
			capacity_gpu_slots = $6, allocated_cpu = $7, allocated_memory = $8, allocated_disk_size = $9,
			allocated_gpu_slots = $10, allocated_vms = $11, metadata = $12, last_heartbeat = $13
		WHERE id = $14
	`

	metadataJSON, _ := json.Marshal(host.Metadata)
	host.LastHeartbeat = time.Now().UTC()

	res, err := r.db.ExecContext(ctx, query,
		host.Name, string(host.Status),
		host.Capacity.CPU, host.Capacity.Memory, host.Capacity.DiskGB, host.Capacity.GPUSlots,
		host.AllocatedResources.CPU, host.AllocatedResources.Memory, host.AllocatedResources.DiskGB,
		host.AllocatedResources.GPUSlots, host.AllocatedResources.VMs,
		metadataJSON, host.LastHeartbeat,
		host.ID,
	)

	if err != nil {
		return fmt.Errorf("update host: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update host rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("host not found: %s", host.ID)
	}

	return nil
}

func (r *HostRepository) Get(ctx context.Context, hostID string) (*models.HostNode, error) {
	query := `
		SELECT
			id, name, status, capacity_cpu, capacity_memory, capacity_disk_size, capacity_gpu_slots,
			allocated_cpu, allocated_memory, allocated_disk_size, allocated_gpu_slots, allocated_vms,
			metadata, last_heartbeat, created_at
		FROM host_nodes WHERE id = $1
	`

	var host models.HostNode
	var metadataJSON []byte

	err := r.db.QueryRowContext(ctx, query, hostID).Scan(
		&host.ID, &host.Name, &host.Status,
		&host.Capacity.CPU, &host.Capacity.Memory, &host.Capacity.DiskGB, &host.Capacity.GPUSlots,
		&host.AllocatedResources.CPU, &host.AllocatedResources.Memory, &host.AllocatedResources.DiskGB,
		&host.AllocatedResources.GPUSlots, &host.AllocatedResources.VMs,
		&metadataJSON, &host.LastHeartbeat, &host.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("host not found: %s", hostID)
		}
		return nil, fmt.Errorf("get host: %w", err)
	}

	if len(metadataJSON) > 0 {
		_ = json.Unmarshal(metadataJSON, &host.Metadata)
	}

	return &host, nil
}

func (r *HostRepository) List(ctx context.Context, filters map[string]string) ([]*models.HostNode, error) {
	query := `
		SELECT
			id, name, status, capacity_cpu, capacity_memory, capacity_disk_size, capacity_gpu_slots,
			allocated_cpu, allocated_memory, allocated_disk_size, allocated_gpu_slots, allocated_vms,
			metadata, last_heartbeat, created_at
		FROM host_nodes WHERE 1=1
	`

	args := []interface{}{}
	argID := 1

	if status, ok := filters["status"]; ok {
		query += fmt.Sprintf(" AND status = $%d", argID)
		args = append(args, status)
		// argID++
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list hosts: %w", err)
	}
	defer rows.Close()

	hosts := []*models.HostNode{}
	for rows.Next() {
		var host models.HostNode
		var metadataJSON []byte

		err := rows.Scan(
			&host.ID, &host.Name, &host.Status,
			&host.Capacity.CPU, &host.Capacity.Memory, &host.Capacity.DiskGB, &host.Capacity.GPUSlots,
			&host.AllocatedResources.CPU, &host.AllocatedResources.Memory, &host.AllocatedResources.DiskGB,
			&host.AllocatedResources.GPUSlots, &host.AllocatedResources.VMs,
			&metadataJSON, &host.LastHeartbeat, &host.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan host: %w", err)
		}

		if len(metadataJSON) > 0 {
			_ = json.Unmarshal(metadataJSON, &host.Metadata)
		}

		hosts = append(hosts, &host)
	}

	return hosts, nil
}

func (r *HostRepository) Delete(ctx context.Context, hostID string) error {
	query := `DELETE FROM host_nodes WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, hostID)
	if err != nil {
		return fmt.Errorf("delete host: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete host rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("host not found: %s", hostID)
	}

	return nil
}
