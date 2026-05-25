package service 

import (
	"context"
	"errors"
	"strings"
	"time"

	"employee-mcp/clients"
	"employee-mcp/models"
)

var ErrInvalidInput = errors.New("invalid input")

type DirectoryService struct {
	client clients.DirectoryClient
}


//accepts some client and returns a pointer to a directory service with that client
//works like a constructor
func NewDirectoryService(client clients.DirectoryClient) *DirectoryService{
	return &DirectoryService{
		client: client,
	}
}

func (s *DirectoryService) GetEmployee(ctx context.Context, id string) (models.Employee, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return models.Employee{}, ErrInvalidInput
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return s.client.GetEmployee(ctx, id)
}

func (s *DirectoryService) SearchEmployees(ctx context.Context, query string) ([]models.Employee, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, ErrInvalidInput
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return s.client.SearchEmployees(ctx, query)
}

func (s *DirectoryService) GetTeam(ctx context.Context, team string) ([]models.Employee, error) {
	team = strings.TrimSpace(team)
	if team == "" {
		return nil, ErrInvalidInput
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return s.client.GetTeam(ctx, team)
}

