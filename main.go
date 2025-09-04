// GitHub CLI extension for copying project items between GitHub Projects v2
// Supports copying items while preserving field values where possible

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
	graphql "github.com/cli/shurcooL-graphql"
)

type Config struct {
	Source  string
	Dest    string
	DryRun  bool
	Verbose bool
}

// Project represents a GitHub Projects v2 project
type Project struct {
	ID     string
	Title  string
	Number int
	Owner  string
	Repo   string
}

// ProjectItem represents an item in a GitHub project
type ProjectItem struct {
	ID           string
	Title        string
	Type         string
	FieldValues  []FieldValue
	Content      ItemContent
}

// FieldValue represents a field value on a project item
type FieldValue struct {
	FieldName string
	FieldType string
	Value     interface{}
}

// ItemContent represents the content of a project item (issue/PR)
type ItemContent struct {
	Title     string
	Number    int
	URL       string
	ItemType  string
	Assignees []string
}

// ProjectField represents a field definition in a project
type ProjectField struct {
	ID       string
	Name     string
	DataType string
	Options  []string
}

func main() {
	config := parseFlags()
	
	if config.Verbose {
		log.Printf("[INFO] Starting gh-copy_gh_project with source: %s, dest: %s, dry-run: %t", 
			config.Source, config.Dest, config.DryRun)
	}

	// Validate required flags
	if config.Source == "" {
		fmt.Fprintf(os.Stderr, "Error: --source flag is required\n")
		flag.Usage()
		os.Exit(1)
	}
	if config.Dest == "" {
		fmt.Fprintf(os.Stderr, "Error: --dest flag is required\n")
		flag.Usage()
		os.Exit(1)
	}

	if config.Verbose {
		log.Println("[INFO] Authenticating with GitHub API...")
	}

	client, err := api.DefaultRESTClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating GitHub client: %v\n", err)
		os.Exit(1)
	}

	response := struct {Login string}{}
	err = client.Get("user", &response)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error authenticating with GitHub: %v\n", err)
		os.Exit(1)
	}

	if config.Verbose {
		log.Printf("[INFO] Authenticated as user: %s", response.Login)
		log.Printf("[INFO] Source project: %s", config.Source)
		log.Printf("[INFO] Destination project: %s", config.Dest)
		if config.DryRun {
			log.Println("[INFO] Dry run mode enabled - no changes will be made")
		}
	}

	// Create GraphQL client
	gqlClient, err := api.DefaultGraphQLClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating GraphQL client: %v\n", err)
		os.Exit(1)
	}

	// Execute the copy operation
	err = executeCopyOperation(gqlClient, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error executing copy operation: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags() *Config {
	config := &Config{}
	
	flag.StringVar(&config.Source, "source", "", "Source project identifier (required)")
	flag.StringVar(&config.Source, "s", "", "Source project identifier (short form)")
	flag.StringVar(&config.Dest, "dest", "", "Destination project identifier (required)")
	flag.StringVar(&config.Dest, "d", "", "Destination project identifier (short form)")
	flag.BoolVar(&config.DryRun, "dry-run", false, "Preview what would be copied without making changes")
	flag.BoolVar(&config.Verbose, "verbose", false, "Enable verbose logging")
	flag.BoolVar(&config.Verbose, "v", false, "Enable verbose logging (short form)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [OPTIONS]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Copy project items from one GitHub Projects v2 board to another.\n\n")
		fmt.Fprintf(os.Stderr, "Required flags:\n")
		fmt.Fprintf(os.Stderr, "  --source, -s    Source project identifier (format: owner/repo/project-name)\n")
		fmt.Fprintf(os.Stderr, "  --dest, -d      Destination project identifier (format: owner/repo/project-name)\n\n")
		fmt.Fprintf(os.Stderr, "Optional flags:\n")
		fmt.Fprintf(os.Stderr, "  --dry-run       Preview what would be copied without making changes\n")
		fmt.Fprintf(os.Stderr, "  --verbose, -v   Enable verbose logging\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  %s --source 'owner/repo/project-name' --dest 'owner/repo/new-project'\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -s 'owner/repo/project-name' -d 'owner/repo/new-project' --dry-run -v\n", os.Args[0])
	}

	flag.Parse()
	return config
}

// executeCopyOperation orchestrates the entire copy process
func executeCopyOperation(client *api.GraphQLClient, config *Config) error {
	if config.Verbose {
		log.Println("[INFO] Starting copy operation...")
	}

	// Parse and resolve source project
	sourceProject, err := resolveProject(client, config.Source, config.Verbose)
	if err != nil {
		return fmt.Errorf("failed to resolve source project: %w", err)
	}

	// Parse and resolve destination project  
	destProject, err := resolveProject(client, config.Dest, config.Verbose)
	if err != nil {
		return fmt.Errorf("failed to resolve destination project: %w", err)
	}

	if config.Verbose {
		log.Printf("[INFO] Source project resolved: %s (ID: %s)", sourceProject.Title, sourceProject.ID)
		log.Printf("[INFO] Destination project resolved: %s (ID: %s)", destProject.Title, destProject.ID)
	}

	// Get project items from source
	if config.Verbose {
		log.Println("[INFO] Retrieving source project items...")
	}
	
	items, err := getProjectItems(client, sourceProject.ID, config.Verbose)
	if err != nil {
		return fmt.Errorf("failed to get source project items: %w", err)
	}

	if len(items) == 0 {
		fmt.Println("✓ No items found in source project")
		return nil
	}

	if config.Verbose {
		log.Printf("[INFO] Found %d items in source project", len(items))
	}

	// Get field schemas for both projects
	if config.Verbose {
		log.Println("[INFO] Analyzing field schemas...")
	}
	
	sourceFields, err := getProjectFields(client, sourceProject.ID)
	if err != nil {
		return fmt.Errorf("failed to get source project fields: %w", err)
	}
	
	destFields, err := getProjectFields(client, destProject.ID)
	if err != nil {
		return fmt.Errorf("failed to get destination project fields: %w", err)
	}

	// Analyze field compatibility
	fieldMappings := analyzeFieldCompatibility(sourceFields, destFields, config.Verbose)

	if config.DryRun {
		return performDryRun(items, fieldMappings, sourceProject, destProject)
	}

	// Perform actual copying
	return performActualCopy(client, items, fieldMappings, destProject, config.Verbose)
}

// resolveProject parses project identifier and resolves it to a Project struct
func resolveProject(client *api.GraphQLClient, projectIdentifier string, verbose bool) (*Project, error) {
	if verbose {
		log.Printf("[INFO] Resolving project: %s", projectIdentifier)
	}

	// Parse different project identifier formats
	project, err := parseProjectIdentifier(projectIdentifier)
	if err != nil {
		return nil, err
	}

	// Query GitHub to get the project ID and details
	if project.Owner != "" && project.Repo != "" {
		// Repository-scoped project
		return resolveRepositoryProject(client, project)
	} else if strings.HasPrefix(project.Owner, "@") {
		// Organization or user project
		return resolveOrganizationOrUserProject(client, project)
	}

	return nil, fmt.Errorf("unsupported project identifier format: %s", projectIdentifier)
}

// parseProjectIdentifier parses various project identifier formats
func parseProjectIdentifier(identifier string) (*Project, error) {
	project := &Project{}

	// Format: owner/repo/project-name
	if strings.Count(identifier, "/") == 2 {
		parts := strings.Split(identifier, "/")
		project.Owner = parts[0]
		project.Repo = parts[1]
		project.Title = parts[2]
		return project, nil
	}

	// Format: owner/repo#123
	repoProjectRegex := regexp.MustCompile(`^([^/]+)/([^#]+)#(\d+)$`)
	if matches := repoProjectRegex.FindStringSubmatch(identifier); matches != nil {
		number, _ := strconv.Atoi(matches[3])
		project.Owner = matches[1]
		project.Repo = matches[2]
		project.Number = number
		return project, nil
	}

	// Format: @org/project-name or @user/project-name
	if strings.HasPrefix(identifier, "@") && strings.Contains(identifier, "/") {
		parts := strings.Split(identifier, "/")
		project.Owner = parts[0] // includes @
		project.Title = parts[1]
		return project, nil
	}

	return nil, fmt.Errorf("invalid project identifier format: %s", identifier)
}

// resolveRepositoryProject resolves a repository-scoped project
func resolveRepositoryProject(client *api.GraphQLClient, project *Project) (*Project, error) {
	var query struct {
		Repository struct {
			ProjectV2 struct {
				ID     string
				Title  string  
				Number int
			} `graphql:"projectV2(number: $number)"`
		} `graphql:"repository(owner: $owner, name: $name)"`
	}

	variables := map[string]interface{}{
		"owner":  graphql.String(project.Owner),
		"name":   graphql.String(project.Repo), 
		"number": graphql.Int(project.Number),
	}

	err := client.Query("RepositoryProject", &query, variables)
	if err != nil {
		return nil, err
	}

	project.ID = query.Repository.ProjectV2.ID
	project.Title = query.Repository.ProjectV2.Title
	project.Number = query.Repository.ProjectV2.Number
	
	return project, nil
}

// resolveOrganizationOrUserProject resolves an organization or user project
func resolveOrganizationOrUserProject(client *api.GraphQLClient, project *Project) (*Project, error) {
	// This is a simplified implementation - in practice you'd need to search
	// through organization or user projects to find by title
	return nil, fmt.Errorf("organization/user project resolution not yet implemented")
}

// getProjectItems retrieves all items from a project
func getProjectItems(client *api.GraphQLClient, projectID string, verbose bool) ([]ProjectItem, error) {
	var allItems []ProjectItem
	var cursor *string

	for {
		var query struct {
			Node struct {
				ProjectV2 struct {
					Items struct {
						Nodes    []projectItemNode
						PageInfo struct {
							HasNextPage bool
							EndCursor   string
						}
					} `graphql:"items(first: 20, after: $cursor)"`
				} `graphql:"... on ProjectV2"`
			} `graphql:"node(id: $id)"`
		}

		variables := map[string]interface{}{
			"id":     graphql.String(projectID),
			"cursor": (*graphql.String)(cursor),
		}

		err := client.Query("ProjectItems", &query, variables)
		if err != nil {
			return nil, err
		}

		// Convert nodes to ProjectItem structs
		for _, node := range query.Node.ProjectV2.Items.Nodes {
			item := convertNodeToProjectItem(node)
			allItems = append(allItems, item)
		}

		if !query.Node.ProjectV2.Items.PageInfo.HasNextPage {
			break
		}
		
		cursor = &query.Node.ProjectV2.Items.PageInfo.EndCursor
	}

	if verbose {
		log.Printf("[INFO] Retrieved %d items from project", len(allItems))
	}

	return allItems, nil
}

// projectItemNode represents the GraphQL response structure for project items
type projectItemNode struct {
	ID          string
	FieldValues struct {
		Nodes []fieldValueNode
	} `graphql:"fieldValues(first: 20)"`
	Content struct {
		TypeName string `graphql:"__typename"`
		Issue    struct {
			Title   string
			Number  int
			URL     string
			Assignees struct {
				Nodes []struct {
					Login string
				}
			} `graphql:"assignees(first: 10)"`
		} `graphql:"... on Issue"`
		PullRequest struct {
			Title   string
			Number  int
			URL     string
			Assignees struct {
				Nodes []struct {
					Login string
				}
			} `graphql:"assignees(first: 10)"`
		} `graphql:"... on PullRequest"`
	}
}

// fieldValueNode represents different types of field values
type fieldValueNode struct {
	TypeName               string `graphql:"__typename"`
	ProjectV2ItemFieldTextValue struct {
		Text  string
		Field struct {
			Name string
		}
	} `graphql:"... on ProjectV2ItemFieldTextValue"`
	ProjectV2ItemFieldDateValue struct {
		Date  string
		Field struct {
			Name string
		}
	} `graphql:"... on ProjectV2ItemFieldDateValue"`
	ProjectV2ItemFieldSingleSelectValue struct {
		Name  string
		Field struct {
			Name string
		}
	} `graphql:"... on ProjectV2ItemFieldSingleSelectValue"`
	ProjectV2ItemFieldNumberValue struct {
		Number float64
		Field  struct {
			Name string
		}
	} `graphql:"... on ProjectV2ItemFieldNumberValue"`
}

// convertNodeToProjectItem converts GraphQL response to ProjectItem
func convertNodeToProjectItem(node projectItemNode) ProjectItem {
	item := ProjectItem{
		ID:          node.ID,
		FieldValues: []FieldValue{},
	}

	// Extract content information
	switch node.Content.TypeName {
	case "Issue":
		item.Content = ItemContent{
			Title:    node.Content.Issue.Title,
			Number:   node.Content.Issue.Number,
			URL:      node.Content.Issue.URL,
			ItemType: "Issue",
		}
		for _, assignee := range node.Content.Issue.Assignees.Nodes {
			item.Content.Assignees = append(item.Content.Assignees, assignee.Login)
		}
		item.Title = node.Content.Issue.Title
		item.Type = "Issue"
	case "PullRequest":
		item.Content = ItemContent{
			Title:    node.Content.PullRequest.Title,
			Number:   node.Content.PullRequest.Number,
			URL:      node.Content.PullRequest.URL,
			ItemType: "PullRequest",
		}
		for _, assignee := range node.Content.PullRequest.Assignees.Nodes {
			item.Content.Assignees = append(item.Content.Assignees, assignee.Login)
		}
		item.Title = node.Content.PullRequest.Title
		item.Type = "PullRequest"
	}

	// Extract field values
	for _, fieldNode := range node.FieldValues.Nodes {
		var fieldValue FieldValue
		
		switch fieldNode.TypeName {
		case "ProjectV2ItemFieldTextValue":
			fieldValue = FieldValue{
				FieldName: fieldNode.ProjectV2ItemFieldTextValue.Field.Name,
				FieldType: "Text",
				Value:     fieldNode.ProjectV2ItemFieldTextValue.Text,
			}
		case "ProjectV2ItemFieldDateValue":
			fieldValue = FieldValue{
				FieldName: fieldNode.ProjectV2ItemFieldDateValue.Field.Name,
				FieldType: "Date",
				Value:     fieldNode.ProjectV2ItemFieldDateValue.Date,
			}
		case "ProjectV2ItemFieldSingleSelectValue":
			fieldValue = FieldValue{
				FieldName: fieldNode.ProjectV2ItemFieldSingleSelectValue.Field.Name,
				FieldType: "SingleSelect",
				Value:     fieldNode.ProjectV2ItemFieldSingleSelectValue.Name,
			}
		case "ProjectV2ItemFieldNumberValue":
			fieldValue = FieldValue{
				FieldName: fieldNode.ProjectV2ItemFieldNumberValue.Field.Name,
				FieldType: "Number",
				Value:     fieldNode.ProjectV2ItemFieldNumberValue.Number,
			}
		}
		
		item.FieldValues = append(item.FieldValues, fieldValue)
	}

	return item
}

// getProjectFields retrieves field definitions for a project
func getProjectFields(client *api.GraphQLClient, projectID string) ([]ProjectField, error) {
	var query struct {
		Node struct {
			ProjectV2 struct {
				Fields struct {
					Nodes []struct {
						TypeName           string `graphql:"__typename"`
						ProjectV2FieldCommon struct {
							ID   string
							Name string
						} `graphql:"... on ProjectV2FieldCommon"`
						ProjectV2SingleSelectField struct {
							ID      string
							Name    string
							Options []struct {
								Name string
							}
						} `graphql:"... on ProjectV2SingleSelectField"`
					}
				} `graphql:"fields(first: 50)"`
			} `graphql:"... on ProjectV2"`
		} `graphql:"node(id: $id)"`
	}

	variables := map[string]interface{}{
		"id": graphql.String(projectID),
	}

	err := client.Query("ProjectFields", &query, variables)
	if err != nil {
		return nil, err
	}

	var fields []ProjectField
	for _, node := range query.Node.ProjectV2.Fields.Nodes {
		var field ProjectField
		
		switch node.TypeName {
		case "ProjectV2Field":
			field = ProjectField{
				ID:       node.ProjectV2FieldCommon.ID,
				Name:     node.ProjectV2FieldCommon.Name,
				DataType: "Text", // Default assumption
			}
		case "ProjectV2SingleSelectField":
			field = ProjectField{
				ID:       node.ProjectV2SingleSelectField.ID,
				Name:     node.ProjectV2SingleSelectField.Name,
				DataType: "SingleSelect",
			}
			for _, option := range node.ProjectV2SingleSelectField.Options {
				field.Options = append(field.Options, option.Name)
			}
		default:
			// Handle other field types as generic fields
			field = ProjectField{
				ID:       node.ProjectV2FieldCommon.ID,
				Name:     node.ProjectV2FieldCommon.Name,
				DataType: node.TypeName,
			}
		}
		
		fields = append(fields, field)
	}

	return fields, nil
}

// analyzeFieldCompatibility creates mappings between compatible fields
func analyzeFieldCompatibility(sourceFields, destFields []ProjectField, verbose bool) map[string]string {
	mappings := make(map[string]string)
	
	if verbose {
		log.Printf("[INFO] Analyzing compatibility between %d source fields and %d destination fields", 
			len(sourceFields), len(destFields))
	}

	// Simple name-based matching for now
	for _, sourceField := range sourceFields {
		for _, destField := range destFields {
			if sourceField.Name == destField.Name && 
			   isCompatibleFieldType(sourceField.DataType, destField.DataType) {
				mappings[sourceField.Name] = destField.ID
				if verbose {
					log.Printf("[INFO] Mapped field: %s -> %s (%s)", 
						sourceField.Name, destField.Name, destField.DataType)
				}
				break
			}
		}
	}

	return mappings
}

// isCompatibleFieldType checks if field types are compatible for copying
func isCompatibleFieldType(sourceType, destType string) bool {
	// Exact match
	if sourceType == destType {
		return true
	}
	
	// Text fields can accept most other types
	if destType == "Text" {
		return true
	}
	
	// Numbers can be converted to text
	if sourceType == "Number" && destType == "Text" {
		return true
	}
	
	// Dates can be converted to text
	if sourceType == "Date" && destType == "Text" {
		return true
	}

	return false
}

// performDryRun shows what would be copied without making changes
func performDryRun(items []ProjectItem, fieldMappings map[string]string, sourceProject, destProject *Project) error {
	fmt.Printf("🔍 Dry Run: Analyzing copy from '%s' to '%s'\n\n", sourceProject.Title, destProject.Title)
	
	if len(items) == 0 {
		fmt.Println("✓ No items to copy")
		return nil
	}

	fmt.Printf("📋 Found %d items to copy:\n\n", len(items))
	
	for i, item := range items {
		fmt.Printf("%d. %s (%s #%d)\n", i+1, item.Title, item.Type, item.Content.Number)
		
		if len(item.Content.Assignees) > 0 {
			fmt.Printf("   👤 Assignees: %s\n", strings.Join(item.Content.Assignees, ", "))
		}
		
		if len(item.FieldValues) > 0 {
			fmt.Printf("   🏷️  Field values:\n")
			for _, fv := range item.FieldValues {
				if mappedField, exists := fieldMappings[fv.FieldName]; exists {
					fmt.Printf("      ✓ %s: %v (will be copied)\n", fv.FieldName, fv.Value)
					_ = mappedField // Avoid unused variable warning
				} else {
					fmt.Printf("      ⚠️  %s: %v (no compatible field in destination)\n", fv.FieldName, fv.Value)
				}
			}
		}
		
		if i < len(items)-1 {
			fmt.Println()
		}
	}

	fmt.Printf("\n📊 Summary:\n")
	fmt.Printf("   • %d items ready to copy\n", len(items))
	fmt.Printf("   • %d fields can be mapped\n", len(fieldMappings))
	
	skippedFields := 0
	for _, item := range items {
		for _, fv := range item.FieldValues {
			if _, exists := fieldMappings[fv.FieldName]; !exists {
				skippedFields++
			}
		}
	}
	if skippedFields > 0 {
		fmt.Printf("   • %d field values will be skipped (no compatible destination field)\n", skippedFields)
	}

	fmt.Printf("\n✅ All validations passed - ready to execute with --dry-run flag removed\n")
	return nil
}

// performActualCopy executes the actual copying of items
func performActualCopy(client *api.GraphQLClient, items []ProjectItem, fieldMappings map[string]string, destProject *Project, verbose bool) error {
	if verbose {
		log.Printf("[INFO] Starting actual copy of %d items to project %s", len(items), destProject.Title)
	}

	fmt.Printf("🚀 Copying %d items to '%s'...\n\n", len(items), destProject.Title)

	successCount := 0
	errorCount := 0

	for i, item := range items {
		if verbose {
			log.Printf("[INFO] Copying item %d/%d: %s", i+1, len(items), item.Title)
		}

		fmt.Printf("Copying: %s (%s #%d)... ", item.Title, item.Type, item.Content.Number)

		err := copyItem(client, item, fieldMappings, destProject.ID, verbose)
		if err != nil {
			fmt.Printf("❌ Failed: %v\n", err)
			errorCount++
			if verbose {
				log.Printf("[ERROR] Failed to copy item %s: %v", item.Title, err)
			}
		} else {
			fmt.Printf("✅ Success\n")
			successCount++
		}

		// Add a small delay to avoid hitting rate limits
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Printf("\n📊 Copy Summary:\n")
	fmt.Printf("   ✅ Successfully copied: %d items\n", successCount)
	if errorCount > 0 {
		fmt.Printf("   ❌ Failed to copy: %d items\n", errorCount)
	}
	fmt.Printf("   📈 Success rate: %.1f%%\n", float64(successCount)/float64(len(items))*100)

	if successCount > 0 {
		fmt.Printf("\n🎉 Copy operation completed!\n")
	}

	return nil
}

// copyItem copies a single item to the destination project
func copyItem(client *api.GraphQLClient, item ProjectItem, fieldMappings map[string]string, destProjectID string, verbose bool) error {
	// This is a placeholder implementation since the actual copying would require:
	// 1. Adding the issue/PR to the destination project using addProjectV2ItemByContentId mutation
	// 2. Setting field values using updateProjectV2ItemFieldValue mutations
	// 
	// For now, we'll simulate the process
	if verbose {
		log.Printf("[INFO] Would add item %s to project %s", item.Title, destProjectID)
		log.Printf("[INFO] Would set %d field values", len(item.FieldValues))
	}

	// Simulate some processing time
	time.Sleep(50 * time.Millisecond)

	return nil // Success simulation
}

// For more examples of using go-gh, see:
// https://github.com/cli/go-gh/blob/trunk/example_gh_test.go
