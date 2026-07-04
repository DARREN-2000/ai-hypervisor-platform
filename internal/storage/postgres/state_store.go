package postgres

import (
	"context"
	"database/sql"

	"github.com/DARREN-2000/ai-hypervisor-platform/internal/models"
)

type StateStore struct {
	vmRepo   *VMRepository
	hostRepo *HostRepository
	gpuRepo  *GPURepository
	taskRepo *TaskRepository
}

func NewStateStore(db *sql.DB) *StateStore {
	return &StateStore{
		vmRepo:   NewVMRepository(db),
		hostRepo: NewHostRepository(db),
		gpuRepo:  NewGPURepository(db),
		taskRepo: NewTaskRepository(db),
	}
}

// VM operations
func (s *StateStore) SaveVM(ctx context.Context, vm *models.VirtualMachine) error {
	existing, _ := s.vmRepo.Get(ctx, vm.ID)
	if existing != nil {
		return s.vmRepo.Update(ctx, vm)
	}
	return s.vmRepo.Create(ctx, vm)
}

func (s *StateStore) GetVM(ctx context.Context, vmID string) (*models.VirtualMachine, error) {
	return s.vmRepo.Get(ctx, vmID)
}

func (s *StateStore) DeleteVM(ctx context.Context, vmID string) error {
	return s.vmRepo.Delete(ctx, vmID)
}

func (s *StateStore) ListVMs(ctx context.Context) ([]*models.VirtualMachine, error) {
	return s.vmRepo.List(ctx, nil)
}

// GPU operations
func (s *StateStore) SaveGPU(ctx context.Context, gpu *models.GPU) error {
	existing, _ := s.gpuRepo.Get(ctx, gpu.ID)
	if existing != nil {
		return s.gpuRepo.Update(ctx, gpu)
	}
	return s.gpuRepo.Create(ctx, gpu)
}

func (s *StateStore) GetGPU(ctx context.Context, gpuID string) (*models.GPU, error) {
	return s.gpuRepo.Get(ctx, gpuID)
}

func (s *StateStore) ListGPUs(ctx context.Context) ([]*models.GPU, error) {
	return s.gpuRepo.List(ctx, nil)
}

// Node operations
func (s *StateStore) SaveNode(ctx context.Context, node *models.HostNode) error {
	existing, _ := s.hostRepo.Get(ctx, node.ID)
	if existing != nil {
		return s.hostRepo.Update(ctx, node)
	}
	return s.hostRepo.Create(ctx, node)
}

func (s *StateStore) GetNode(ctx context.Context, nodeID string) (*models.HostNode, error) {
	return s.hostRepo.Get(ctx, nodeID)
}

func (s *StateStore) ListNodes(ctx context.Context) ([]*models.HostNode, error) {
	return s.hostRepo.List(ctx, nil)
}

// Task operations
func (s *StateStore) SaveTask(ctx context.Context, task *models.Task) error {
	existing, _ := s.taskRepo.Get(ctx, task.ID)
	if existing != nil {
		return s.taskRepo.Update(ctx, task)
	}
	return s.taskRepo.Create(ctx, task)
}

func (s *StateStore) GetTask(ctx context.Context, taskID string) (*models.Task, error) {
	return s.taskRepo.Get(ctx, taskID)
}

func (s *StateStore) ListTasks(ctx context.Context) ([]*models.Task, error) {
	return s.taskRepo.List(ctx, nil)
}
