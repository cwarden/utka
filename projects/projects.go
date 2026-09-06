package projects

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/octoberswimmer/utka/client"
)

type ProjectManager struct {
	client *client.Client
}

func NewProjectManager(c *client.Client) *ProjectManager {
	return &ProjectManager{client: c}
}

type Project struct {
	GID           string     `json:"gid"`
	ResourceType  string     `json:"resource_type"`
	Name          string     `json:"name"`
	Archived      bool       `json:"archived"`
	Color         string     `json:"color,omitempty"`
	CreatedAt     string     `json:"created_at,omitempty"`
	CurrentStatus *Status    `json:"current_status,omitempty"`
	DueDate       string     `json:"due_date,omitempty"`
	DueOn         string     `json:"due_on,omitempty"`
	HTMLNotes     string     `json:"html_notes,omitempty"`
	Members       []Member   `json:"members,omitempty"`
	ModifiedAt    string     `json:"modified_at,omitempty"`
	Notes         string     `json:"notes,omitempty"`
	Public        bool       `json:"public"`
	StartOn       string     `json:"start_on,omitempty"`
	DefaultView   string     `json:"default_view,omitempty"`
	Followers     []Member   `json:"followers,omitempty"`
	Icon          string     `json:"icon,omitempty"`
	Owner         *Member    `json:"owner,omitempty"`
	PermalinkURL  string     `json:"permalink_url,omitempty"`
	ProjectBrief  *Brief     `json:"project_brief,omitempty"`
	Team          *Team      `json:"team,omitempty"`
	Workspace     *Workspace `json:"workspace,omitempty"`

	CustomFieldSettings []CustomFieldSetting `json:"custom_field_settings,omitempty"`
}

type CustomFieldSetting struct {
	GID          string       `json:"gid"`
	ResourceType string       `json:"resource_type"`
	IsImportant  bool         `json:"is_important"`
	CustomField  *CustomField `json:"custom_field,omitempty"`
}

type CustomField struct {
	GID             string       `json:"gid"`
	ResourceType    string       `json:"resource_type"`
	Name            string       `json:"name,omitempty"`
	Description     string       `json:"description,omitempty"`
	ResourceSubtype string       `json:"resource_subtype,omitempty"`
	Type            string       `json:"type,omitempty"`
	EnumOptions     []EnumOption `json:"enum_options,omitempty"`
}

type EnumOption struct {
	GID          string `json:"gid"`
	ResourceType string `json:"resource_type"`
	Name         string `json:"name,omitempty"`
	Enabled      bool   `json:"enabled"`
	Color        string `json:"color,omitempty"`
}

type Status struct {
	GID          string  `json:"gid"`
	ResourceType string  `json:"resource_type"`
	Title        string  `json:"title,omitempty"`
	Text         string  `json:"text,omitempty"`
	HTMLText     string  `json:"html_text,omitempty"`
	Color        string  `json:"color,omitempty"`
	Author       *Member `json:"author,omitempty"`
	CreatedAt    string  `json:"created_at,omitempty"`
	CreatedBy    *Member `json:"created_by,omitempty"`
	ModifiedAt   string  `json:"modified_at,omitempty"`
}

type Member struct {
	GID          string `json:"gid"`
	ResourceType string `json:"resource_type"`
	Name         string `json:"name,omitempty"`
}

type Brief struct {
	GID          string `json:"gid"`
	ResourceType string `json:"resource_type"`
}

type Team struct {
	GID          string `json:"gid"`
	ResourceType string `json:"resource_type"`
	Name         string `json:"name,omitempty"`
}

type Workspace struct {
	GID          string `json:"gid"`
	ResourceType string `json:"resource_type"`
	Name         string `json:"name,omitempty"`
}

type ProjectsResponse struct {
	Data     []Project `json:"data"`
	NextPage *NextPage `json:"next_page,omitempty"`
}

type ProjectResponse struct {
	Data *Project `json:"data"`
}

type NextPage struct {
	Offset string `json:"offset,omitempty"`
	Path   string `json:"path,omitempty"`
	URI    string `json:"uri,omitempty"`
}

func (pm *ProjectManager) ListByWorkspace(workspaceGID string, archived bool, limit int) ([]Project, error) {
	allProjects := []Project{}
	params := url.Values{}
	params.Add("workspace", workspaceGID)
	params.Add("archived", fmt.Sprintf("%t", archived))
	if limit > 0 {
		params.Add("limit", fmt.Sprintf("%d", limit))
	}
	params.Add("opt_fields", "name,archived,created_at,modified_at,due_date,start_on,notes,public,color,owner.name,current_status.title,current_status.color")

	for {
		endpoint := "/projects"
		respBody, err := pm.client.Get(endpoint, params)
		if err != nil {
			return nil, fmt.Errorf("failed to list projects: %w", err)
		}

		var response ProjectsResponse
		if err := json.Unmarshal(respBody, &response); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}

		allProjects = append(allProjects, response.Data...)

		if response.NextPage == nil || response.NextPage.Offset == "" {
			break
		}

		params.Set("offset", response.NextPage.Offset)
	}

	return allProjects, nil
}

func (pm *ProjectManager) ListByTeam(teamGID string, archived bool, limit int) ([]Project, error) {
	allProjects := []Project{}
	params := url.Values{}
	params.Add("team", teamGID)
	params.Add("archived", fmt.Sprintf("%t", archived))
	if limit > 0 {
		params.Add("limit", fmt.Sprintf("%d", limit))
	}
	params.Add("opt_fields", "name,archived,created_at,modified_at,due_date,start_on,notes,public,color,owner.name,current_status.title,current_status.color")

	for {
		endpoint := "/projects"
		respBody, err := pm.client.Get(endpoint, params)
		if err != nil {
			return nil, fmt.Errorf("failed to list projects: %w", err)
		}

		var response ProjectsResponse
		if err := json.Unmarshal(respBody, &response); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}

		allProjects = append(allProjects, response.Data...)

		if response.NextPage == nil || response.NextPage.Offset == "" {
			break
		}

		params.Set("offset", response.NextPage.Offset)
	}

	return allProjects, nil
}

func (pm *ProjectManager) Get(projectGID string) (*Project, error) {
	endpoint := fmt.Sprintf("/projects/%s", projectGID)
	params := url.Values{}
	params.Add("opt_fields", strings.Join([]string{
		"name,archived,created_at,modified_at,due_date,start_on,notes,html_notes,public,color",
		"owner.name,current_status,team.name,workspace.name,followers.name,members.name",
		"permalink_url,default_view,icon",
		"custom_field_settings.is_important",
		"custom_field_settings.custom_field.gid",
		"custom_field_settings.custom_field.name",
		"custom_field_settings.custom_field.description",
		"custom_field_settings.custom_field.type",
		"custom_field_settings.custom_field.resource_subtype",
		"custom_field_settings.custom_field.enum_options.gid",
		"custom_field_settings.custom_field.enum_options.name",
		"custom_field_settings.custom_field.enum_options.enabled",
		"custom_field_settings.custom_field.enum_options.color",
	}, ","))

	respBody, err := pm.client.Get(endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	var response ProjectResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Data, nil
}
