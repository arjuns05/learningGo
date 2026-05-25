go.mod is a human readable manifest of the modules and required dependencies

go.sum is a crypto checksum for each dependency

from the folder employee-mcp 

go build -o employee-mcp-server
cd testclient
go run .
here we have a command that spawns a child process to run our MCP server
in this we basically call getEmployee
output should be my name and software engineer intern