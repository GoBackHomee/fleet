package domain

import (
	"context"
	"errors"
	"time"
)

// NodeStatus represents the health of a Core node
type NodeStatus string

const (
	NodeStatusOnline  NodeStatus = "online"
	NodeStatusOffline NodeStatus = "offline"
	NodeStatusBusy    NodeStatus = "busy"
)

// Node represents a Core instance in the fleet
type Node struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Endpoint      string     `json:"endpoint"`
	Status        NodeStatus `json:"status"`
	Capacity      int        `json:"capacity"` // e.g., max projects
	Load          int        `json:"load"`     // current projects
	LastHeartbeat time.Time  `json:"last_heartbeat"`
}

// NodeRepository defines interface for storing node data
type NodeRepository interface {
	Register(ctx context.Context, node *Node) error
	Get(ctx context.Context, id string) (*Node, error)
	List(ctx context.Context) ([]Node, error)
	UpdateStatus(ctx context.Context, id string, status NodeStatus) error
}

// FleetService handles orchestration logic
type FleetService struct {
	repo NodeRepository
}

func NewFleetService(repo NodeRepository) *FleetService {
	return &FleetService{repo: repo}
}

func (s *FleetService) RegisterNode(ctx context.Context, name, endpoint string) (*Node, error) {
	if name == "" || endpoint == "" {
		return nil, errors.New("name and endpoint required")
	}

	node := &Node{
		ID:            GenerateID(),
		Name:          name,
		Endpoint:      endpoint,
		Status:        NodeStatusOnline,
		LastHeartbeat: time.Now(),
	}

	if err := s.repo.Register(ctx, node); err != nil {
		return nil, err
	}

	return node, nil
}

func GenerateID() string {
	return time.Now().Format("20060102150405")
}
