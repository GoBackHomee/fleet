package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gobackhomee/fleet/internal/domain"
	"github.com/gobackhomee/sdk/config"
)

// InMemoryNodeRepo mock
type InMemoryNodeRepo struct{}

func (r *InMemoryNodeRepo) Register(ctx context.Context, node *domain.Node) error    { return nil }
func (r *InMemoryNodeRepo) Get(ctx context.Context, id string) (*domain.Node, error) { return nil, nil }
func (r *InMemoryNodeRepo) List(ctx context.Context) ([]domain.Node, error)          { return nil, nil }
func (r *InMemoryNodeRepo) UpdateStatus(ctx context.Context, id string, status domain.NodeStatus) error {
	return nil
}

func main() {
	// 1. Load Config
	cfg := config.FleetConfig{
		NodeID:   "master-01",
		NodeName: "Master Node",
	}

	log.Printf("Starting Fleet Manager: %s", cfg.NodeName)

	// 2. Initialize Services
	repo := &InMemoryNodeRepo{}
	svc := domain.NewFleetService(repo)

	// 3. Start HTTP Server
	http.HandleFunc("/api/nodes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			// Register node logic
			node, _ := svc.RegisterNode(r.Context(), "worker-01", "http://worker:8080")
			json.NewEncoder(w).Encode(node)
		}
	})

	log.Fatal(http.ListenAndServe(":9090", nil))
}
