package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/octoberswimmer/utka/projects"
)

func TestPrintProjectDetails(t *testing.T) {
	project := &projects.Project{
		GID:          "1200000000000001",
		Name:         "Example Project",
		PermalinkURL: "https://app.asana.com/0/1200000000000001",
		Public:       true,
		DefaultView:  "board",
		CreatedAt:    "2026-01-15T18:03:23.852Z",
		Owner:        &projects.Member{GID: "1300000000000001", Name: "Alice Example"},
		Team:         &projects.Team{GID: "1400000000000001", Name: "Example Team"},
		Workspace:    &projects.Workspace{GID: "1100000000000001", Name: "example.com"},
		Members: []projects.Member{
			{GID: "1300000000000002", Name: "Bob Example"},
		},
		Notes: "Example project notes",
		CustomFieldSettings: []projects.CustomFieldSetting{
			{
				GID:         "1500000000000011",
				IsImportant: true,
				CustomField: &projects.CustomField{
					GID:             "1500000000000001",
					Name:            "Account Lead",
					Description:     "Person responsible for the account.",
					Type:            "text",
					ResourceSubtype: "text",
				},
			},
			{
				GID: "1500000000000012",
				CustomField: &projects.CustomField{
					GID:             "1500000000000002",
					Name:            "Status",
					Type:            "enum",
					ResourceSubtype: "enum",
					EnumOptions: []projects.EnumOption{
						{GID: "1600000000000001", Name: "Ticket Created", Enabled: true},
						{GID: "1600000000000002", Name: "Retired Status", Enabled: false},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	printProjectDetails(&buf, project)
	out := buf.String()

	want := []string{
		"Example Project",
		"GID:          1200000000000001",
		"URL:          https://app.asana.com/0/1200000000000001",
		"Owner:        Alice Example (GID: 1300000000000001)",
		"Team:         Example Team (GID: 1400000000000001)",
		"Workspace:    example.com (GID: 1100000000000001)",
		"Default View: board",
		"Public:       true",
		"  - Bob Example (GID: 1300000000000002)",
		"Custom Fields (2):",
		"  - Account Lead (text) *",
		"      GID: 1500000000000001",
		"      Person responsible for the account.",
		"  - Status (enum)",
		"        - Ticket Created (GID: 1600000000000001)",
		"        - Retired Status (GID: 1600000000000002) [disabled]",
		"Example project notes",
	}

	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output missing %q\ngot:\n%s", w, out)
		}
	}

	if strings.Contains(out, "[ARCHIVED]") {
		t.Errorf("unarchived project should not be labeled archived:\n%s", out)
	}
}

func TestPrintProjectDetailsArchivedWithoutCustomFields(t *testing.T) {
	project := &projects.Project{
		GID:      "1200000000000002",
		Name:     "Archived Example Project",
		Archived: true,
	}

	var buf bytes.Buffer
	printProjectDetails(&buf, project)
	out := buf.String()

	if !strings.Contains(out, "Archived Example Project [ARCHIVED]") {
		t.Errorf("archived project should be labeled archived:\ngot:\n%s", out)
	}

	// A project with no custom fields should omit the section entirely rather
	// than printing an empty heading.
	if strings.Contains(out, "Custom Fields") {
		t.Errorf("expected no custom fields section:\ngot:\n%s", out)
	}

	if !strings.Contains(out, "URL:          https://app.asana.com/0/1200000000000002") {
		t.Errorf("expected fallback URL:\ngot:\n%s", out)
	}
}

func TestPrintProjectDetailsSkipsNilCustomField(t *testing.T) {
	project := &projects.Project{
		GID:  "1",
		Name: "Sparse",
		CustomFieldSettings: []projects.CustomFieldSetting{
			{GID: "setting-without-field"},
		},
	}

	var buf bytes.Buffer
	printProjectDetails(&buf, project)

	if strings.Contains(buf.String(), "setting-without-field") {
		t.Errorf("a setting with no custom field should be skipped:\ngot:\n%s", buf.String())
	}
}
