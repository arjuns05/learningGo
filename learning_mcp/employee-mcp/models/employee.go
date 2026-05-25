package models 

type Employee struct {
	ID string `json:"ID" jsonschema:"employee ID`
	Name  string `json:"name" jsonschema:"employee name"`
	Team  string `json:"team" jsonschema:"team name"`
	Title string `json:"title" jsonschema:"job title"`

}