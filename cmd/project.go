package cmd

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/octoberswimmer/utka/projects"
	"github.com/spf13/cobra"
)

var projectManager *projects.ProjectManager

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage Asana projects",
	Long:  `Commands for listing and retrieving information about Asana projects.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		rootCmd.PersistentPreRun(cmd, args)
		projectManager = projects.NewProjectManager(asanaClient)
	},
}

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List projects",
	Long:  `List all projects in a workspace or team.`,
	Run: func(cmd *cobra.Command, args []string) {
		workspace, _ := cmd.Flags().GetString("workspace")
		team, _ := cmd.Flags().GetString("team")
		archived, _ := cmd.Flags().GetBool("archived")
		limit, _ := cmd.Flags().GetInt("limit")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		if workspace == "" && team == "" {
			log.Fatal("Either workspace or team GID is required")
		}

		if workspace != "" && team != "" {
			log.Fatal("Please specify either workspace or team, not both")
		}

		var projectsList []projects.Project
		var err error

		if workspace != "" {
			projectsList, err = projectManager.ListByWorkspace(workspace, archived, limit)
		} else {
			projectsList, err = projectManager.ListByTeam(team, archived, limit)
		}

		if err != nil {
			log.Fatalf("Failed to list projects: %v", err)
		}

		if jsonOutput {
			printJSON(projectsList)
			return
		}

		// Pretty print projects
		if len(projectsList) == 0 {
			fmt.Println("No projects found")
			return
		}

		fmt.Printf("Found %d project(s):\n\n", len(projectsList))
		for _, project := range projectsList {
			status := ""
			if project.Archived {
				status = " [ARCHIVED]"
			}

			fmt.Printf("• %s%s\n", project.Name, status)
			fmt.Printf("  GID: %s\n", project.GID)

			if project.Color != "" {
				fmt.Printf("  Color: %s\n", project.Color)
			}

			if project.Owner != nil && project.Owner.Name != "" {
				fmt.Printf("  Owner: %s\n", project.Owner.Name)
			}

			if project.CurrentStatus != nil && project.CurrentStatus.Title != "" {
				fmt.Printf("  Status: %s (%s)\n", project.CurrentStatus.Title, project.CurrentStatus.Color)
			}

			if project.DueDate != "" {
				fmt.Printf("  Due: %s\n", project.DueDate)
			}

			if project.Notes != "" {
				// Truncate notes if too long
				notes := strings.ReplaceAll(project.Notes, "\n", " ")
				if len(notes) > 100 {
					notes = notes[:97] + "..."
				}
				fmt.Printf("  Notes: %s\n", notes)
			}

			fmt.Println()
		}
	},
}

var projectGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get project details",
	Long:  `Retrieve detailed information about a specific project, including its custom fields.`,
	Run: func(cmd *cobra.Command, args []string) {
		gid, _ := cmd.Flags().GetString("gid")
		if gid == "" {
			log.Fatal("Project GID is required")
		}
		jsonOutput, _ := cmd.Flags().GetBool("json")

		project, err := projectManager.Get(gid)
		if err != nil {
			log.Fatalf("Failed to get project: %v", err)
		}

		if jsonOutput {
			printJSON(project)
			return
		}

		printProjectDetails(os.Stdout, project)
	},
}

func printProjectDetails(w io.Writer, project *projects.Project) {
	archived := ""
	if project.Archived {
		archived = " [ARCHIVED]"
	}

	fmt.Fprintf(w, "%s%s\n", project.Name, archived)
	fmt.Fprintln(w, strings.Repeat("=", 80))

	fmt.Fprintf(w, "GID:          %s\n", project.GID)
	if project.PermalinkURL != "" {
		fmt.Fprintf(w, "URL:          %s\n", project.PermalinkURL)
	} else {
		fmt.Fprintf(w, "URL:          https://app.asana.com/0/%s\n", project.GID)
	}

	if project.Owner != nil && project.Owner.Name != "" {
		fmt.Fprintf(w, "Owner:        %s (GID: %s)\n", project.Owner.Name, project.Owner.GID)
	}

	if project.Team != nil && project.Team.Name != "" {
		fmt.Fprintf(w, "Team:         %s (GID: %s)\n", project.Team.Name, project.Team.GID)
	}

	if project.Workspace != nil && project.Workspace.Name != "" {
		fmt.Fprintf(w, "Workspace:    %s (GID: %s)\n", project.Workspace.Name, project.Workspace.GID)
	}

	if project.CurrentStatus != nil && project.CurrentStatus.Title != "" {
		if project.CurrentStatus.Color != "" {
			fmt.Fprintf(w, "Status:       %s (%s)\n", project.CurrentStatus.Title, project.CurrentStatus.Color)
		} else {
			fmt.Fprintf(w, "Status:       %s\n", project.CurrentStatus.Title)
		}
	}

	if project.StartOn != "" {
		fmt.Fprintf(w, "Start Date:   %s\n", project.StartOn)
	}

	if project.DueOn != "" {
		fmt.Fprintf(w, "Due Date:     %s\n", project.DueOn)
	} else if project.DueDate != "" {
		fmt.Fprintf(w, "Due Date:     %s\n", project.DueDate)
	}

	if project.CreatedAt != "" {
		fmt.Fprintf(w, "Created:      %s\n", formatLocalTime(project.CreatedAt))
	}

	if project.ModifiedAt != "" {
		fmt.Fprintf(w, "Modified:     %s\n", formatLocalTime(project.ModifiedAt))
	}

	if project.Color != "" {
		fmt.Fprintf(w, "Color:        %s\n", project.Color)
	}

	if project.DefaultView != "" {
		fmt.Fprintf(w, "Default View: %s\n", project.DefaultView)
	}

	fmt.Fprintf(w, "Public:       %t\n", project.Public)

	if len(project.Members) > 0 {
		fmt.Fprintf(w, "\nMembers:\n")
		for _, member := range project.Members {
			fmt.Fprintf(w, "  - %s (GID: %s)\n", member.Name, member.GID)
		}
	}

	if len(project.Followers) > 0 {
		fmt.Fprintf(w, "\nFollowers:\n")
		for _, follower := range project.Followers {
			fmt.Fprintf(w, "  - %s (GID: %s)\n", follower.Name, follower.GID)
		}
	}

	printProjectCustomFields(w, project.CustomFieldSettings)

	if project.Notes != "" {
		fmt.Fprintf(w, "\nNotes:\n")
		fmt.Fprintln(w, strings.Repeat("-", 80))
		fmt.Fprintln(w, project.Notes)
		fmt.Fprintln(w, strings.Repeat("-", 80))
	}
}

func printProjectCustomFields(w io.Writer, settings []projects.CustomFieldSetting) {
	if len(settings) == 0 {
		return
	}

	fmt.Fprintf(w, "\nCustom Fields (%d):\n", len(settings))
	for _, setting := range settings {
		field := setting.CustomField
		if field == nil {
			continue
		}

		fieldType := field.ResourceSubtype
		if fieldType == "" {
			fieldType = field.Type
		}

		important := ""
		if setting.IsImportant {
			important = " *"
		}

		fmt.Fprintf(w, "  - %s (%s)%s\n", field.Name, fieldType, important)
		fmt.Fprintf(w, "      GID: %s\n", field.GID)

		if field.Description != "" {
			fmt.Fprintf(w, "      %s\n", field.Description)
		}

		if len(field.EnumOptions) > 0 {
			fmt.Fprintf(w, "      Options:\n")
			for _, option := range field.EnumOptions {
				disabled := ""
				if !option.Enabled {
					disabled = " [disabled]"
				}
				fmt.Fprintf(w, "        - %s (GID: %s)%s\n", option.Name, option.GID, disabled)
			}
		}
	}

	fmt.Fprintf(w, "\n  * shown in the project's task list\n")
}

func init() {
	projectListCmd.Flags().String("workspace", "", "Workspace GID")
	projectListCmd.Flags().String("team", "", "Team GID")
	projectListCmd.Flags().Bool("archived", false, "Include archived projects")
	projectListCmd.Flags().Int("limit", 0, "Limit number of results (0 for all)")
	projectListCmd.Flags().Bool("json", false, "Output as JSON")

	projectGetCmd.Flags().String("gid", "", "Project GID")
	projectGetCmd.Flags().Bool("json", false, "Output as JSON")
	projectGetCmd.MarkFlagRequired("gid")

	projectCmd.AddCommand(projectListCmd)
	projectCmd.AddCommand(projectGetCmd)

	rootCmd.AddCommand(projectCmd)
}
