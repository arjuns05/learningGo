package main 

import (
	"context" 
	"errors"
	"fmt"
	"log"
	"employee-mcp/clients"
	"employee-mcp/models"
	"employee-mcp/service"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

//these are models to define input/output of each API endpoint

type GetEmployeeInput struct {
	ID string `json:"id" jsonschema:"employee ID, for example e1`
}

type GetEmployeeOutput struct {
	Employee models.Employee `json:"employee" jsonschema:"the employee record"`
}

type SearchEmployeesInput struct {
	Query string `json:"query" jsonschema:"name, team, or title search query"`
}

type SearchEmployeesOutput struct {
	Employees []models.Employee `json:"employees" jsonschema:"matching employees"`
	Count     int               `json:"count" jsonschema:"number of matching employees"`
}

type GetTeamSummaryInput struct {
	Team string `json:"team" jsonschema:"team name, for example Platform"`
}

type GetTeamSummaryOutput struct {
	Team      string            `json:"team" jsonschema:"team name"`
	Count     int               `json:"count" jsonschema:"number of employees on the team"`
	Employees []models.Employee `json:"employees" jsonschema:"employees on the team"`
}


type EmployeeMCPServer struct {
	directory *service.DirectoryService
}

func NewEmployeeMCPServer(directory *service.DirectoryService) *EmployeeMCPServer {
	return &EmployeeMCPServer{
		directory: directory,
	}
}

/*
general structure is that these are all methods belonging to EmployeeMCPServer
we basically use the directory and call the service function
if error return error, empty dict
otherwise return a populated dict with the employee that we found using our service

*/

func (s *EmployeeMCPServer) GetEmployee(
	ctx context.Context, 
	req *mcp.CallToolRequest, 
	input GetEmployeeInput,
) (*mcp.CallToolResult, GetEmployeeOutput, error){
	employee, err := s.directory.GetEmployee(ctx, input.ID)
	if err != nil{
		return nil, GetEmployeeOutput{}, mapError(err)
	}

	return nil, GetEmployeeOutput{Employee: employee}, nil
}


func (s *EmployeeMCPServer) SearchEmployees(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input SearchEmployeesInput,
) (*mcp.CallToolResult, SearchEmployeesOutput, error) {
	employees, err := s.directory.SearchEmployees(ctx, input.Query)
	if err != nil {
		return nil, SearchEmployeesOutput{}, mapError(err)
	}

	return nil, SearchEmployeesOutput{
		Employees: employees,
		Count:     len(employees),
	}, nil
}

func (s *EmployeeMCPServer) GetTeamSummary(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input GetTeamSummaryInput,
) (*mcp.CallToolResult, GetTeamSummaryOutput, error) {
	employees, err := s.directory.GetTeam(ctx, input.Team)
	if err != nil {
		return nil, GetTeamSummaryOutput{}, mapError(err)
	}

	return nil, GetTeamSummaryOutput{
		Team:      input.Team,
		Count:     len(employees),
		Employees: employees,
	}, nil
}

//basically maps which error

func mapError(err error) error {

	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return fmt.Errorf("Invalid input: %w", err)
	case errors.Is(err, clients.ErrEmployeeNotFound):
		return fmt.Errorf("employee not found: %w", err)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("backend timeout: %w", err)
	case errors.Is(err, context.Canceled):
		return fmt.Errorf("request canceled: %w", err)
	default:
		return fmt.Errorf("backend error: %w", err)
	}

}

func main(){
	client := clients.NewMockDirectoryClient()
	directoryService := service.NewDirectoryService(client)
	employeeServer := NewEmployeeMCPServer(directoryService)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "employee-directory",
		Version: "v1.0.0",
	}, nil)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_employee",
			Description: "Look up one employee by employee ID.",
		},
		employeeServer.GetEmployee,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "search_employees",
			Description: "Search employees by name, team, or title.",
		},
		employeeServer.SearchEmployees,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_team_summary",
			Description: "Get all employees on a team and return a team summary.",
		},
		employeeServer.GetTeamSummary,
	)

	log.Println("Employee Directory MCP server running on stdio")

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}