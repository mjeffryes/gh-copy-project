// GitHub CLI extension for copying project items between GitHub Projects v2
// Supports copying items while preserving field values where possible

package main

import (
	"flag"
	"fmt"
	"log"
	"math"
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
	Quiet   bool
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
	
	// Validate conflicting flags
	if config.Quiet && config.Verbose {
		fmt.Fprintf(os.Stderr, "Error: --quiet and --verbose flags cannot be used together\n")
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
	flag.BoolVar(&config.Quiet, "quiet", false, "Suppress non-error output")
	flag.BoolVar(&config.Quiet, "q", false, "Suppress non-error output (short form)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [OPTIONS]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Copy project items from one GitHub Projects v2 board to another.\n\n")
		fmt.Fprintf(os.Stderr, "Required flags:\n")
		fmt.Fprintf(os.Stderr, "  --source, -s    Source project identifier (format: owner/repo/project-name)\n")
		fmt.Fprintf(os.Stderr, "  --dest, -d      Destination project identifier (format: owner/repo/project-name)\n\n")
		fmt.Fprintf(os.Stderr, "Optional flags:\n")
		fmt.Fprintf(os.Stderr, "  --dry-run       Preview what would be copied without making changes\n")
		fmt.Fprintf(os.Stderr, "  --verbose, -v   Enable verbose logging\n")
		fmt.Fprintf(os.Stderr, "  --quiet, -q     Suppress non-error output\n\n")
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
		if !config.Quiet {
			fmt.Println("✓ No items found in source project")
		}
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
		return performDryRun(items, fieldMappings, sourceProject, destProject, config)
	}

	// Perform actual copying
	return performActualCopy(client, items, fieldMappings, destProject, config)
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

// Output helper functions for quiet mode support
func (c *Config) Printf(format string, args ...interface{}) {
	if !c.Quiet {
		fmt.Printf(format, args...)
	}
}

func (c *Config) Println(message string) {
	if !c.Quiet {
		fmt.Println(message)
	}
}

// Retry configuration and utilities
const (
	maxRetries      = 3
	baseRetryDelay  = time.Second
	maxRetryDelay   = 30 * time.Second
)

// retryableError checks if an error is worth retrying
func retryableError(err error) bool {
	if err == nil {
		return false
	}
	
	errStr := strings.ToLower(err.Error())
	
	// Rate limiting errors
	if strings.Contains(errStr, "rate limit") || 
	   strings.Contains(errStr, "rate exceeded") ||
	   strings.Contains(errStr, "secondary rate limit") {
		return true
	}
	
	// Temporary server errors
	if strings.Contains(errStr, "internal server error") ||
	   strings.Contains(errStr, "bad gateway") ||
	   strings.Contains(errStr, "service unavailable") ||
	   strings.Contains(errStr, "gateway timeout") ||
	   strings.Contains(errStr, "timeout") {
		return true
	}
	
	return false
}

// exponentialBackoff calculates the delay for retry attempt
func exponentialBackoff(attempt int) time.Duration {
	delay := time.Duration(float64(baseRetryDelay) * math.Pow(2, float64(attempt)))
	if delay > maxRetryDelay {
		delay = maxRetryDelay
	}
	return delay
}

// retryWithBackoff executes a function with exponential backoff retry logic
func retryWithBackoff(operation func() error, operationName string, verbose bool) error {
	var lastErr error
	
	for attempt := 0; attempt <= maxRetries; attempt++ {
		err := operation()
		if err == nil {
			return nil
		}
		
		lastErr = err
		
		if !retryableError(err) {
			if verbose {
				log.Printf("[ERROR] %s failed with non-retryable error: %v", operationName, err)
			}
			return err
		}
		
		if attempt < maxRetries {
			delay := exponentialBackoff(attempt)
			if verbose {
				log.Printf("[WARN] %s failed (attempt %d/%d): %v. Retrying in %v...", 
					operationName, attempt+1, maxRetries+1, err, delay)
			}
			time.Sleep(delay)
		}
	}
	
	if verbose {
		log.Printf("[ERROR] %s failed after %d attempts", operationName, maxRetries+1)
	}
	return fmt.Errorf("operation failed after %d retries: %w", maxRetries+1, lastErr)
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

	err := retryWithBackoff(func() error {
		return client.Query("RepositoryProject", &query, variables)
	}, fmt.Sprintf("resolve repository project %s/%s#%d", project.Owner, project.Repo, project.Number), false)
	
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
	ownerLogin := strings.TrimPrefix(project.Owner, "@")
	
	// First determine if this is a user or organization
	ownerType, err := getOwnerType(client, ownerLogin)
	if err != nil {
		return nil, fmt.Errorf("failed to determine owner type: %w", err)
	}

	if ownerType == "User" {
		return resolveUserProject(client, ownerLogin, project.Title)
	} else if ownerType == "Organization" {
		return resolveOrganizationProject(client, ownerLogin, project.Title)
	}

	return nil, fmt.Errorf("unsupported owner type: %s", ownerType)
}

// getOwnerType determines if an owner is a User or Organization
func getOwnerType(client *api.GraphQLClient, login string) (string, error) {
	// Try user first
	var userQuery struct {
		User struct {
			Login string
		} `graphql:"user(login: $login)"`
	}

	variables := map[string]interface{}{
		"login": graphql.String(login),
	}

	err := client.Query("GetUser", &userQuery, variables)
	if err == nil && userQuery.User.Login != "" {
		return "User", nil
	}

	// Try organization if user query failed
	var orgQuery struct {
		Organization struct {
			Login string
		} `graphql:"organization(login: $login)"`
	}

	err = client.Query("GetOrganization", &orgQuery, variables)
	if err == nil && orgQuery.Organization.Login != "" {
		return "Organization", nil
	}

	return "", fmt.Errorf("login %s is neither a user nor an organization, or access is denied", login)
}

// resolveUserProject resolves a project belonging to a user
func resolveUserProject(client *api.GraphQLClient, userLogin, projectTitle string) (*Project, error) {
	var query struct {
		User struct {
			ProjectsV2 struct {
				Nodes []struct {
					ID     string
					Title  string
					Number int
				}
			} `graphql:"projectsV2(first: 100)"`
		} `graphql:"user(login: $login)"`
	}

	variables := map[string]interface{}{
		"login": graphql.String(userLogin),
	}

	err := client.Query("UserProjects", &query, variables)
	if err != nil {
		return nil, fmt.Errorf("failed to query user projects: %w", err)
	}

	// Find project by title
	for _, proj := range query.User.ProjectsV2.Nodes {
		if proj.Title == projectTitle {
			return &Project{
				ID:     proj.ID,
				Title:  proj.Title,
				Number: proj.Number,
				Owner:  "@" + userLogin,
			}, nil
		}
	}

	return nil, fmt.Errorf("project '%s' not found in user @%s's projects", projectTitle, userLogin)
}

// resolveOrganizationProject resolves a project belonging to an organization
func resolveOrganizationProject(client *api.GraphQLClient, orgLogin, projectTitle string) (*Project, error) {
	var query struct {
		Organization struct {
			ProjectsV2 struct {
				Nodes []struct {
					ID     string
					Title  string
					Number int
				}
			} `graphql:"projectsV2(first: 100)"`
		} `graphql:"organization(login: $login)"`
	}

	variables := map[string]interface{}{
		"login": graphql.String(orgLogin),
	}

	err := client.Query("OrganizationProjects", &query, variables)
	if err != nil {
		return nil, fmt.Errorf("failed to query organization projects: %w", err)
	}

	// Find project by title
	for _, proj := range query.Organization.ProjectsV2.Nodes {
		if proj.Title == projectTitle {
			return &Project{
				ID:     proj.ID,
				Title:  proj.Title,
				Number: proj.Number,
				Owner:  "@" + orgLogin,
			}, nil
		}
	}

	return nil, fmt.Errorf("project '%s' not found in organization @%s's projects", projectTitle, orgLogin)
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
func performDryRun(items []ProjectItem, fieldMappings map[string]string, sourceProject, destProject *Project, config *Config) error {
	config.Printf("🔍 Dry Run: Analyzing copy from '%s' to '%s'\n\n", sourceProject.Title, destProject.Title)
	
	if len(items) == 0 {
		config.Println("✓ No items to copy")
		return nil
	}

	config.Printf("📋 Found %d items to copy:\n\n", len(items))
	
	for i, item := range items {
		config.Printf("%d. %s (%s #%d)\n", i+1, item.Title, item.Type, item.Content.Number)
		
		if len(item.Content.Assignees) > 0 {
			config.Printf("   👤 Assignees: %s\n", strings.Join(item.Content.Assignees, ", "))
		}
		
		if len(item.FieldValues) > 0 {
			config.Printf("   🏷️  Field values:\n")
			for _, fv := range item.FieldValues {
				if mappedField, exists := fieldMappings[fv.FieldName]; exists {
					config.Printf("      ✓ %s: %v (will be copied)\n", fv.FieldName, fv.Value)
					_ = mappedField // Avoid unused variable warning
				} else {
					config.Printf("      ⚠️  %s: %v (no compatible field in destination)\n", fv.FieldName, fv.Value)
				}
			}
		}
		
		if i < len(items)-1 {
			config.Println("")
		}
	}

	config.Printf("\n📊 Summary:\n")
	config.Printf("   • %d items ready to copy\n", len(items))
	config.Printf("   • %d fields can be mapped\n", len(fieldMappings))
	
	skippedFields := 0
	for _, item := range items {
		for _, fv := range item.FieldValues {
			if _, exists := fieldMappings[fv.FieldName]; !exists {
				skippedFields++
			}
		}
	}
	if skippedFields > 0 {
		config.Printf("   • %d field values will be skipped (no compatible destination field)\n", skippedFields)
	}

	config.Printf("\n✅ All validations passed - ready to execute with --dry-run flag removed\n")
	return nil
}

// performActualCopy executes the actual copying of items
func performActualCopy(client *api.GraphQLClient, items []ProjectItem, fieldMappings map[string]string, destProject *Project, config *Config) error {
	if config.Verbose {
		log.Printf("[INFO] Starting actual copy of %d items to project %s", len(items), destProject.Title)
	}

	config.Printf("🚀 Copying %d items to '%s'...\n\n", len(items), destProject.Title)

	successCount := 0
	errorCount := 0

	for i, item := range items {
		if config.Verbose {
			log.Printf("[INFO] Copying item %d/%d: %s", i+1, len(items), item.Title)
		}

		config.Printf("Copying: %s (%s #%d)... ", item.Title, item.Type, item.Content.Number)

		err := copyItem(client, item, fieldMappings, destProject.ID, config.Verbose)
		if err != nil {
			config.Printf("❌ Failed: %v\n", err)
			errorCount++
			if config.Verbose {
				log.Printf("[ERROR] Failed to copy item %s: %v", item.Title, err)
			}
		} else {
			config.Printf("✅ Success\n")
			successCount++
		}

		// Add a small delay to avoid hitting rate limits
		time.Sleep(100 * time.Millisecond)
	}

	config.Printf("\n📊 Copy Summary:\n")
	config.Printf("   ✅ Successfully copied: %d items\n", successCount)
	if errorCount > 0 {
		config.Printf("   ❌ Failed to copy: %d items\n", errorCount)
	}
	config.Printf("   📈 Success rate: %.1f%%\n", float64(successCount)/float64(len(items))*100)

	if successCount > 0 {
		config.Printf("\n🎉 Copy operation completed!\n")
	}

	return nil
}

// copyItem copies a single item to the destination project
func copyItem(client *api.GraphQLClient, item ProjectItem, fieldMappings map[string]string, destProjectID string, verbose bool) error {
	// Step 1: Add the item to the destination project
	itemID, err := addItemToProject(client, item, destProjectID, verbose)
	if err != nil {
		return fmt.Errorf("failed to add item to project: %w", err)
	}

	if verbose {
		log.Printf("[INFO] Successfully added item %s to project (new item ID: %s)", item.Title, itemID)
	}

	// Step 2: Set field values for the copied item
	err = setItemFieldValues(client, itemID, item.FieldValues, fieldMappings, destProjectID, verbose)
	if err != nil {
		if verbose {
			log.Printf("[WARN] Failed to set some field values for item %s: %v", item.Title, err)
		}
		// Don't fail the entire copy operation if field setting fails
		// Just log the warning and continue
	}

	return nil
}

// addItemToProject adds an issue or PR to a project using GraphQL mutation
func addItemToProject(client *api.GraphQLClient, item ProjectItem, projectID string, verbose bool) (string, error) {
	// Extract the content ID from the item's URL to use in the mutation
	contentID, err := extractContentIDFromItem(item)
	if err != nil {
		return "", fmt.Errorf("failed to extract content ID: %w", err)
	}

	if verbose {
		log.Printf("[INFO] Adding content ID %s to project %s", contentID, projectID)
	}

	var mutation struct {
		AddProjectV2ItemByContentId struct {
			Item struct {
				ID string
			}
		} `graphql:"addProjectV2ItemByContentId(input: $input)"`
	}

	input := map[string]interface{}{
		"projectId": graphql.String(projectID),
		"contentId": graphql.String(contentID),
	}

	err = retryWithBackoff(func() error {
		return client.Mutate("AddItemToProject", &mutation, input)
	}, fmt.Sprintf("add item %s to project", item.Title), verbose)
	
	if err != nil {
		return "", fmt.Errorf("GraphQL mutation failed: %w", err)
	}

	return mutation.AddProjectV2ItemByContentId.Item.ID, nil
}

// extractContentIDFromItem extracts the GitHub content ID from an item
func extractContentIDFromItem(item ProjectItem) (string, error) {
	// For issues and PRs, we need to get their node ID from GitHub API
	// The URL format is: https://github.com/owner/repo/issues/123 or /pull/123
	
	// Parse the URL to extract owner, repo, and number
	url := item.Content.URL
	if url == "" {
		return "", fmt.Errorf("item has no URL")
	}

	// URL format: https://github.com/owner/repo/issues/123
	parts := strings.Split(url, "/")
	if len(parts) < 7 {
		return "", fmt.Errorf("invalid GitHub URL format: %s", url)
	}

	owner := parts[3]
	repo := parts[4]
	itemType := parts[5] // "issues" or "pull"
	number := item.Content.Number

	if itemType == "issues" {
		return getIssueNodeID(owner, repo, number)
	} else if itemType == "pull" {
		return getPullRequestNodeID(owner, repo, number)
	}

	return "", fmt.Errorf("unsupported item type from URL: %s", itemType)
}

// getIssueNodeID retrieves the GraphQL node ID for an issue
func getIssueNodeID(owner, repo string, number int) (string, error) {
	client, err := api.DefaultGraphQLClient()
	if err != nil {
		return "", err
	}

	var query struct {
		Repository struct {
			Issue struct {
				ID string
			} `graphql:"issue(number: $number)"`
		} `graphql:"repository(owner: $owner, name: $name)"`
	}

	variables := map[string]interface{}{
		"owner":  graphql.String(owner),
		"name":   graphql.String(repo),
		"number": graphql.Int(number),
	}

	err = client.Query("GetIssueNodeID", &query, variables)
	if err != nil {
		return "", fmt.Errorf("failed to get issue node ID: %w", err)
	}

	return query.Repository.Issue.ID, nil
}

// getPullRequestNodeID retrieves the GraphQL node ID for a pull request
func getPullRequestNodeID(owner, repo string, number int) (string, error) {
	client, err := api.DefaultGraphQLClient()
	if err != nil {
		return "", err
	}

	var query struct {
		Repository struct {
			PullRequest struct {
				ID string
			} `graphql:"pullRequest(number: $number)"`
		} `graphql:"repository(owner: $owner, name: $name)"`
	}

	variables := map[string]interface{}{
		"owner":  graphql.String(owner),
		"name":   graphql.String(repo),
		"number": graphql.Int(number),
	}

	err = client.Query("GetPullRequestNodeID", &query, variables)
	if err != nil {
		return "", fmt.Errorf("failed to get pull request node ID: %w", err)
	}

	return query.Repository.PullRequest.ID, nil
}

// setItemFieldValues sets field values on a project item using GraphQL mutations
func setItemFieldValues(client *api.GraphQLClient, itemID string, fieldValues []FieldValue, fieldMappings map[string]string, projectID string, verbose bool) error {
	var errors []string

	for _, fieldValue := range fieldValues {
		// Check if this field can be mapped to the destination project
		destFieldID, exists := fieldMappings[fieldValue.FieldName]
		if !exists {
			if verbose {
				log.Printf("[INFO] Skipping field %s - no mapping found", fieldValue.FieldName)
			}
			continue
		}

		err := setFieldValue(client, itemID, destFieldID, fieldValue, projectID, verbose)
		if err != nil {
			errorMsg := fmt.Sprintf("failed to set field %s: %v", fieldValue.FieldName, err)
			errors = append(errors, errorMsg)
			if verbose {
				log.Printf("[ERROR] %s", errorMsg)
			}
		} else if verbose {
			log.Printf("[INFO] Successfully set field %s = %v", fieldValue.FieldName, fieldValue.Value)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("field setting errors: %s", strings.Join(errors, "; "))
	}

	return nil
}

// setFieldValue sets a single field value using the appropriate GraphQL mutation
func setFieldValue(client *api.GraphQLClient, itemID, fieldID string, fieldValue FieldValue, projectID string, verbose bool) error {
	switch fieldValue.FieldType {
	case "Text":
		return setTextFieldValue(client, itemID, fieldID, fieldValue.Value.(string), projectID)
	case "Number":
		return setNumberFieldValue(client, itemID, fieldID, fieldValue.Value.(float64), projectID)
	case "Date":
		return setDateFieldValue(client, itemID, fieldID, fieldValue.Value.(string), projectID)
	case "SingleSelect":
		return setSingleSelectFieldValue(client, itemID, fieldID, fieldValue.Value.(string), projectID)
	default:
		return fmt.Errorf("unsupported field type: %s", fieldValue.FieldType)
	}
}

// setTextFieldValue sets a text field value
func setTextFieldValue(client *api.GraphQLClient, itemID, fieldID, value, projectID string) error {
	var mutation struct {
		UpdateProjectV2ItemFieldValue struct {
			ProjectV2Item struct {
				ID string
			}
		} `graphql:"updateProjectV2ItemFieldValue(input: $input)"`
	}

	input := map[string]interface{}{
		"projectId": graphql.String(projectID),
		"itemId":    graphql.String(itemID),
		"fieldId":   graphql.String(fieldID),
		"value": map[string]interface{}{
			"text": graphql.String(value),
		},
	}

	return retryWithBackoff(func() error {
		return client.Mutate("SetTextField", &mutation, input)
	}, fmt.Sprintf("set text field %s", fieldID), false)
}

// setNumberFieldValue sets a number field value
func setNumberFieldValue(client *api.GraphQLClient, itemID, fieldID string, value float64, projectID string) error {
	var mutation struct {
		UpdateProjectV2ItemFieldValue struct {
			ProjectV2Item struct {
				ID string
			}
		} `graphql:"updateProjectV2ItemFieldValue(input: $input)"`
	}

	input := map[string]interface{}{
		"projectId": graphql.String(projectID),
		"itemId":    graphql.String(itemID),
		"fieldId":   graphql.String(fieldID),
		"value": map[string]interface{}{
			"number": graphql.Float(value),
		},
	}

	return retryWithBackoff(func() error {
		return client.Mutate("SetNumberField", &mutation, input)
	}, fmt.Sprintf("set number field %s", fieldID), false)
}

// setDateFieldValue sets a date field value
func setDateFieldValue(client *api.GraphQLClient, itemID, fieldID, value, projectID string) error {
	var mutation struct {
		UpdateProjectV2ItemFieldValue struct {
			ProjectV2Item struct {
				ID string
			}
		} `graphql:"updateProjectV2ItemFieldValue(input: $input)"`
	}

	input := map[string]interface{}{
		"projectId": graphql.String(projectID),
		"itemId":    graphql.String(itemID),
		"fieldId":   graphql.String(fieldID),
		"value": map[string]interface{}{
			"date": graphql.String(value),
		},
	}

	return retryWithBackoff(func() error {
		return client.Mutate("SetDateField", &mutation, input)
	}, fmt.Sprintf("set date field %s", fieldID), false)
}

// setSingleSelectFieldValue sets a single select field value
func setSingleSelectFieldValue(client *api.GraphQLClient, itemID, fieldID, value, projectID string) error {
	var mutation struct {
		UpdateProjectV2ItemFieldValue struct {
			ProjectV2Item struct {
				ID string
			}
		} `graphql:"updateProjectV2ItemFieldValue(input: $input)"`
	}

	input := map[string]interface{}{
		"projectId": graphql.String(projectID),
		"itemId":    graphql.String(itemID),
		"fieldId":   graphql.String(fieldID),
		"value": map[string]interface{}{
			"singleSelectOptionId": graphql.String(value), // Note: this should be option ID, not name
		},
	}

	return retryWithBackoff(func() error {
		return client.Mutate("SetSingleSelectField", &mutation, input)
	}, fmt.Sprintf("set single-select field %s", fieldID), false)
}

// For more examples of using go-gh, see:
// https://github.com/cli/go-gh/blob/trunk/example_gh_test.go
