package clients

import (
	"context"
	"employee-mcp/models"
	"errors"
	"strings"
	"time"
)

var ErrEmployeeNotFound = errors.New("employee not found")

//take these methods, and anything here can be treated as a DirectoryClient

type DirectoryClient interface {
	GetEmployee(ctx context.Context, id string) (models.Employee, error)
	SearchEmployees(ctx context.Context, query string) ([]models.Employee, error)
	GetTeam(ctx context.Context, team string) ([]models.Employee, error)
}

type MockDirectoryClient struct {
	//key type in brackets, value type after
	employees map[string]models.Employee
}

func NewMockDirectoryClient() *MockDirectoryClient {
	return &MockDirectoryClient{
		employees: map[string]models.Employee{
			"e1": {
				ID:    "e1",
				Name:  "Arjun Sudhalkar",
				Team:  "Platform",
				Title: "Software Engineer Intern",
			},
			"e2": {
				ID:    "e2",
				Name:  "Maya Patel",
				Team:  "Platform",
				Title: "Backend Engineer",
			},
			"e3": {
				ID:    "e3",
				Name:  "Daniel Kim",
				Team:  "Infra",
				Title: "Site Reliability Engineer",
			},
		},
	}
}

// this 1st arg is a receiver type, so types of that struct will have that "method"
func (c *MockDirectoryClient) GetEmployee(ctx context.Context, id string) (models.Employee, error) {
	if err := simulateLatency(ctx); err != nil {
		return models.Employee{}, err
	}

	employee, ok := c.employees[id]
	if !ok {
		return models.Employee{}, ErrEmployeeNotFound
	}
	return employee, nil
}

func (c *MockDirectoryClient) SearchEmployees(ctx context.Context, query string) ([]models.Employee, error) {
	if err := simulateLatency(ctx); err != nil {
		return nil, err
	}

	query = strings.ToLower(query)
	var results []models.Employee

	for _, employee := range c.employees {
		if strings.Contains(strings.ToLower(employee.Name), query) ||
			strings.Contains(strings.ToLower(employee.Team), query) ||
			strings.Contains(strings.ToLower(employee.Title), query) {
			results = append(results, employee)
		}
	}

	return results, nil
}

func (c *MockDirectoryClient) GetTeam(ctx context.Context, team string) ([]models.Employee, error) {
	if err := simulateLatency(ctx); err != nil {
		return nil, err
	}

	team = strings.ToLower(team)
	var results []models.Employee

	for _, employee := range c.employees {
		if strings.ToLower(employee.Team) == team {
			results = append(results, employee)
		}
	}
	return results, nil
}

func simulateLatency(ctx context.Context) error {
	select {
	case <-time.After(100 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
