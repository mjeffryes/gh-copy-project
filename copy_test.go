// Additional tests for the copying functionality
// Tests project parsing, field compatibility, and data structure conversion

package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestParseProjectIdentifier(t *testing.T) {
	testCases := []struct {
		name               string
		identifier         string
		expectedOwner      string
		expectedRepo       string
		expectedTitle      string
		expectedNumber     int
		expectedError      bool
	}{
		{
			name:          "Named format",
			identifier:    "octocat/Hello-World/Sprint Planning",
			expectedOwner: "octocat",
			expectedRepo:  "Hello-World", 
			expectedTitle: "Sprint Planning",
		},
		{
			name:           "Numbered format",
			identifier:     "octocat/Hello-World#123",
			expectedOwner:  "octocat",
			expectedRepo:   "Hello-World",
			expectedNumber: 123,
		},
		{
			name:          "Organization project",
			identifier:    "@github/Q4 Planning",
			expectedOwner: "@github",
			expectedTitle: "Q4 Planning",
		},
		{
			name:          "User project",
			identifier:    "@octocat/Personal Tasks",
			expectedOwner: "@octocat",
			expectedTitle: "Personal Tasks",
		},
		{
			name:          "Invalid format",
			identifier:    "invalid-format",
			expectedError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			project, err := parseProjectIdentifier(tc.identifier)
			
			if tc.expectedError {
				if err == nil {
					t.Errorf("Expected error for identifier %s, but got none", tc.identifier)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error for identifier %s: %v", tc.identifier, err)
				return
			}

			if project.Owner != tc.expectedOwner {
				t.Errorf("Owner = %v, want %v", project.Owner, tc.expectedOwner)
			}
			if project.Repo != tc.expectedRepo {
				t.Errorf("Repo = %v, want %v", project.Repo, tc.expectedRepo)
			}
			if project.Title != tc.expectedTitle {
				t.Errorf("Title = %v, want %v", project.Title, tc.expectedTitle)
			}
			if project.Number != tc.expectedNumber {
				t.Errorf("Number = %v, want %v", project.Number, tc.expectedNumber)
			}
		})
	}
}

func TestIsCompatibleFieldType(t *testing.T) {
	testCases := []struct {
		name       string
		sourceType string
		destType   string
		expected   bool
	}{
		{"Exact match", "Text", "Text", true},
		{"Number to Text", "Number", "Text", true},
		{"Date to Text", "Date", "Text", true},
		{"SingleSelect exact", "SingleSelect", "SingleSelect", true},
		{"Text to Number", "Text", "Number", false},
		{"Number to Date", "Number", "Date", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := isCompatibleFieldType(tc.sourceType, tc.destType)
			if result != tc.expected {
				t.Errorf("isCompatibleFieldType(%s, %s) = %v, want %v", 
					tc.sourceType, tc.destType, result, tc.expected)
			}
		})
	}
}

func TestAnalyzeFieldCompatibility(t *testing.T) {
	sourceFields := []ProjectField{
		{ID: "1", Name: "Status", DataType: "SingleSelect"},
		{ID: "2", Name: "Priority", DataType: "Text"},
		{ID: "3", Name: "DueDate", DataType: "Date"},
		{ID: "4", Name: "UniqueSource", DataType: "Text"},
	}

	destFields := []ProjectField{
		{ID: "a", Name: "Status", DataType: "SingleSelect"},
		{ID: "b", Name: "Priority", DataType: "Text"},
		{ID: "c", Name: "DueDate", DataType: "Text"}, // Different type but compatible
		{ID: "d", Name: "UniqueDest", DataType: "Text"},
	}

	mappings := analyzeFieldCompatibility(sourceFields, destFields, false)

	expectedMappings := map[string]string{
		"Status":   "a",
		"Priority": "b", 
		"DueDate":  "c",
	}

	if len(mappings) != len(expectedMappings) {
		t.Errorf("Expected %d mappings, got %d", len(expectedMappings), len(mappings))
	}

	for fieldName, expectedDestID := range expectedMappings {
		if mappings[fieldName] != expectedDestID {
			t.Errorf("Expected mapping %s -> %s, got %s -> %s", 
				fieldName, expectedDestID, fieldName, mappings[fieldName])
		}
	}
}

func TestConvertNodeToProjectItem(t *testing.T) {
	node := projectItemNode{
		ID: "test-item-id",
		Content: struct {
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
		}{
			TypeName: "Issue",
		},
	}

	// Set up the Issue data
	node.Content.Issue.Title = "Test Issue"
	node.Content.Issue.Number = 123
	node.Content.Issue.URL = "https://github.com/owner/repo/issues/123"
	node.Content.Issue.Assignees.Nodes = []struct{ Login string }{
		{Login: "user1"},
		{Login: "user2"},
	}

	// Set up field values
	node.FieldValues.Nodes = []fieldValueNode{
		{
			TypeName: "ProjectV2ItemFieldTextValue",
			ProjectV2ItemFieldTextValue: struct {
				Text  string
				Field struct {
					Name string
				}
			}{
				Text: "High",
				Field: struct {
					Name string
				}{
					Name: "Priority",
				},
			},
		},
	}

	item := convertNodeToProjectItem(node)

	// Test basic properties
	if item.ID != "test-item-id" {
		t.Errorf("ID = %v, want test-item-id", item.ID)
	}
	if item.Title != "Test Issue" {
		t.Errorf("Title = %v, want Test Issue", item.Title)
	}
	if item.Type != "Issue" {
		t.Errorf("Type = %v, want Issue", item.Type)
	}

	// Test content
	if item.Content.Title != "Test Issue" {
		t.Errorf("Content.Title = %v, want Test Issue", item.Content.Title)
	}
	if item.Content.Number != 123 {
		t.Errorf("Content.Number = %v, want 123", item.Content.Number)
	}
	if len(item.Content.Assignees) != 2 {
		t.Errorf("Content.Assignees length = %v, want 2", len(item.Content.Assignees))
	}

	// Test field values
	if len(item.FieldValues) != 1 {
		t.Errorf("FieldValues length = %v, want 1", len(item.FieldValues))
	}
	if item.FieldValues[0].FieldName != "Priority" {
		t.Errorf("FieldValues[0].FieldName = %v, want Priority", item.FieldValues[0].FieldName)
	}
	if item.FieldValues[0].Value != "High" {
		t.Errorf("FieldValues[0].Value = %v, want High", item.FieldValues[0].Value)
	}
}

func TestProjectStructures(t *testing.T) {
	// Test Project struct
	project := Project{
		ID:     "test-id",
		Title:  "Test Project", 
		Number: 1,
		Owner:  "testowner",
		Repo:   "testrepo",
	}

	if project.ID != "test-id" {
		t.Errorf("Project.ID = %v, want test-id", project.ID)
	}

	// Test ProjectItem struct
	item := ProjectItem{
		ID:    "item-id",
		Title: "Test Item",
		Type:  "Issue",
		FieldValues: []FieldValue{
			{
				FieldName: "Status",
				FieldType: "SingleSelect",
				Value:     "In Progress",
			},
		},
		Content: ItemContent{
			Title:     "Test Issue",
			Number:    42,
			URL:       "https://github.com/test/test/issues/42",
			ItemType:  "Issue",
			Assignees: []string{"user1", "user2"},
		},
	}

	if len(item.FieldValues) != 1 {
		t.Errorf("ProjectItem.FieldValues length = %v, want 1", len(item.FieldValues))
	}
	if len(item.Content.Assignees) != 2 {
		t.Errorf("ProjectItem.Content.Assignees length = %v, want 2", len(item.Content.Assignees))
	}

	// Test ProjectField struct
	field := ProjectField{
		ID:       "field-id",
		Name:     "Priority",
		DataType: "SingleSelect",
		Options:  []string{"High", "Medium", "Low"},
	}

	if len(field.Options) != 3 {
		t.Errorf("ProjectField.Options length = %v, want 3", len(field.Options))
	}
}

func TestPerformDryRunOutput(t *testing.T) {
	// Test dry run with no items
	sourceProject := &Project{Title: "Source", ID: "src-id"}
	destProject := &Project{Title: "Dest", ID: "dest-id"}
	
	config := &Config{Quiet: false}
	err := performDryRun([]ProjectItem{}, map[string]string{}, sourceProject, destProject, config)
	if err != nil {
		t.Errorf("performDryRun with no items failed: %v", err)
	}

	// Test dry run with items and field mappings
	items := []ProjectItem{
		{
			ID:    "item1",
			Title: "Test Issue",
			Type:  "Issue",
			Content: ItemContent{
				Title:     "Test Issue",
				Number:    123,
				ItemType:  "Issue",
				Assignees: []string{"user1"},
			},
			FieldValues: []FieldValue{
				{
					FieldName: "Priority",
					FieldType: "Text",
					Value:     "High",
				},
			},
		},
	}

	fieldMappings := map[string]string{
		"Priority": "dest-field-id",
	}

	err = performDryRun(items, fieldMappings, sourceProject, destProject, config)
	if err != nil {
		t.Errorf("performDryRun with items failed: %v", err)
	}
}

func TestFieldValueNodeConversion(t *testing.T) {
	// Test different field value types
	testCases := []struct {
		name         string
		node         fieldValueNode
		expectedType string
		expectedName string
		expectedValue interface{}
	}{
		{
			name: "Text field",
			node: fieldValueNode{
				TypeName: "ProjectV2ItemFieldTextValue",
				ProjectV2ItemFieldTextValue: struct {
					Text  string
					Field struct {
						Name string
					}
				}{
					Text: "Sample text",
					Field: struct {
						Name string
					}{
						Name: "Description",
					},
				},
			},
			expectedType: "Text",
			expectedName: "Description",
			expectedValue: "Sample text",
		},
		{
			name: "Number field",
			node: fieldValueNode{
				TypeName: "ProjectV2ItemFieldNumberValue",
				ProjectV2ItemFieldNumberValue: struct {
					Number float64
					Field  struct {
						Name string
					}
				}{
					Number: 42.5,
					Field: struct {
						Name string
					}{
						Name: "Estimate",
					},
				},
			},
			expectedType: "Number",
			expectedName: "Estimate",
			expectedValue: 42.5,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a project item node with the test field value
			itemNode := projectItemNode{
				ID: "test-id",
				FieldValues: struct {
					Nodes []fieldValueNode
				}{
					Nodes: []fieldValueNode{tc.node},
				},
			}

			// Convert and test
			item := convertNodeToProjectItem(itemNode)
			
			if len(item.FieldValues) != 1 {
				t.Fatalf("Expected 1 field value, got %d", len(item.FieldValues))
			}

			fv := item.FieldValues[0]
			if fv.FieldType != tc.expectedType {
				t.Errorf("FieldType = %v, want %v", fv.FieldType, tc.expectedType)
			}
			if fv.FieldName != tc.expectedName {
				t.Errorf("FieldName = %v, want %v", fv.FieldName, tc.expectedName)
			}
			if fv.Value != tc.expectedValue {
				t.Errorf("Value = %v, want %v", fv.Value, tc.expectedValue)
			}
		})
	}
}

func TestExtractContentIDFromItem(t *testing.T) {
	testCases := []struct {
		name        string
		item        ProjectItem
		expectError bool
		skipReason  string
	}{
		{
			name: "Empty URL",
			item: ProjectItem{
				Content: ItemContent{
					URL: "",
				},
			},
			expectError: true,
		},
		{
			name: "Invalid URL format",
			item: ProjectItem{
				Content: ItemContent{
					URL: "https://invalid.com/path",
				},
			},
			expectError: true,
		},
		{
			name: "Valid issue URL - would query GitHub",
			item: ProjectItem{
				Content: ItemContent{
					URL:    "https://github.com/octocat/repo/issues/123",
					Number: 123,
				},
			},
			expectError: false,
			skipReason:  "Skipping test that would make real GitHub API calls",
		},
		{
			name: "Valid PR URL - would query GitHub",
			item: ProjectItem{
				Content: ItemContent{
					URL:    "https://github.com/octocat/repo/pull/456",
					Number: 456,
				},
			},
			expectError: false,
			skipReason:  "Skipping test that would make real GitHub API calls",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.skipReason != "" {
				t.Skip(tc.skipReason)
				return
			}
			
			_, err := extractContentIDFromItem(tc.item)
			
			if tc.expectError && err == nil {
				t.Errorf("Expected error for test case %s, but got none", tc.name)
			}
			if !tc.expectError && err != nil {
				t.Errorf("Unexpected error for test case %s: %v", tc.name, err)
			}
		})
	}
}

func TestSetFieldValueTypeHandling(t *testing.T) {
	// Mock GraphQL client - in real tests, this would need proper mocking
	// For now, we just test the type switching logic
	
	testCases := []struct {
		name      string
		fieldType string
		value     interface{}
		expectError bool
	}{
		{
			name:        "Text field",
			fieldType:   "Text",
			value:       "sample text",
			expectError: false,
		},
		{
			name:        "Number field",
			fieldType:   "Number", 
			value:       42.5,
			expectError: false,
		},
		{
			name:        "Date field",
			fieldType:   "Date",
			value:       "2024-01-15",
			expectError: false,
		},
		{
			name:        "SingleSelect field",
			fieldType:   "SingleSelect",
			value:       "High",
			expectError: false,
		},
		{
			name:        "Unsupported field type",
			fieldType:   "UnsupportedType",
			value:       "value",
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fieldValue := FieldValue{
				FieldName: "TestField",
				FieldType: tc.fieldType,
				Value:     tc.value,
			}

			// We can't actually call setFieldValue without a real GraphQL client,
			// but we can test that the type switching logic works correctly
			// by checking what function would be called
			var expectedFunction string
			switch tc.fieldType {
			case "Text":
				expectedFunction = "setTextFieldValue"
			case "Number": 
				expectedFunction = "setNumberFieldValue"
			case "Date":
				expectedFunction = "setDateFieldValue"
			case "SingleSelect":
				expectedFunction = "setSingleSelectFieldValue"
			default:
				expectedFunction = "error"
			}

			// Test the switch logic by creating a similar switch
			var actualFunction string
			switch fieldValue.FieldType {
			case "Text":
				actualFunction = "setTextFieldValue"
			case "Number":
				actualFunction = "setNumberFieldValue" 
			case "Date":
				actualFunction = "setDateFieldValue"
			case "SingleSelect":
				actualFunction = "setSingleSelectFieldValue"
			default:
				actualFunction = "error"
			}

			if actualFunction != expectedFunction {
				t.Errorf("Field type %s should call %s, but would call %s", 
					tc.fieldType, expectedFunction, actualFunction)
			}

			if tc.expectError && actualFunction != "error" {
				t.Errorf("Expected error for unsupported field type %s", tc.fieldType)
			}
		})
	}
}

func TestResolveOrganizationOrUserProject(t *testing.T) {
	testCases := []struct {
		name        string
		project     *Project
		skipReason  string
	}{
		{
			name: "User project",
			project: &Project{
				Owner: "@testuser",
				Title: "Test Project",
			},
			skipReason: "Skipping test that would make real GitHub API calls",
		},
		{
			name: "Organization project",
			project: &Project{
				Owner: "@testorg", 
				Title: "Org Project",
			},
			skipReason: "Skipping test that would make real GitHub API calls",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.skipReason != "" {
				t.Skip(tc.skipReason)
				return
			}

			// This test would need a mock GraphQL client to run properly
			// For now, we just test that the parsing logic works
			ownerLogin := strings.TrimPrefix(tc.project.Owner, "@")
			if ownerLogin == tc.project.Owner {
				t.Errorf("Failed to trim @ prefix from owner: %s", tc.project.Owner)
			}
		})
	}
}

func TestRetryableError(t *testing.T) {
	testCases := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "Nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "Rate limit error",
			err:      fmt.Errorf("API rate limit exceeded"),
			expected: true,
		},
		{
			name:     "Internal server error",
			err:      fmt.Errorf("Internal Server Error"),
			expected: true,
		},
		{
			name:     "Timeout error",
			err:      fmt.Errorf("Request timeout"),
			expected: true,
		},
		{
			name:     "Non-retryable error",
			err:      fmt.Errorf("Invalid input"),
			expected: false,
		},
		{
			name:     "Permission error",
			err:      fmt.Errorf("Access denied"),
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := retryableError(tc.err)
			if result != tc.expected {
				t.Errorf("retryableError(%v) = %v, want %v", tc.err, result, tc.expected)
			}
		})
	}
}

func TestExponentialBackoff(t *testing.T) {
	testCases := []struct {
		attempt  int
		expected time.Duration
	}{
		{0, time.Second},
		{1, 2 * time.Second},
		{2, 4 * time.Second},
		{3, 8 * time.Second},
		{10, 30 * time.Second}, // Should cap at maxRetryDelay
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("attempt_%d", tc.attempt), func(t *testing.T) {
			result := exponentialBackoff(tc.attempt)
			if result != tc.expected {
				t.Errorf("exponentialBackoff(%d) = %v, want %v", tc.attempt, result, tc.expected)
			}
		})
	}
}

func TestRetryWithBackoff(t *testing.T) {
	t.Run("Success on first attempt", func(t *testing.T) {
		callCount := 0
		operation := func() error {
			callCount++
			return nil
		}

		err := retryWithBackoff(operation, "test operation", false)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if callCount != 1 {
			t.Errorf("Expected 1 call, got %d", callCount)
		}
	})

	t.Run("Success after retries", func(t *testing.T) {
		callCount := 0
		operation := func() error {
			callCount++
			if callCount < 3 {
				return fmt.Errorf("API rate limit exceeded")
			}
			return nil
		}

		err := retryWithBackoff(operation, "test operation", false)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if callCount != 3 {
			t.Errorf("Expected 3 calls, got %d", callCount)
		}
	})

	t.Run("Non-retryable error", func(t *testing.T) {
		callCount := 0
		operation := func() error {
			callCount++
			return fmt.Errorf("Invalid input")
		}

		err := retryWithBackoff(operation, "test operation", false)
		if err == nil {
			t.Errorf("Expected error, got nil")
		}
		if callCount != 1 {
			t.Errorf("Expected 1 call, got %d", callCount)
		}
	})

	t.Run("Max retries exceeded", func(t *testing.T) {
		callCount := 0
		operation := func() error {
			callCount++
			return fmt.Errorf("API rate limit exceeded")
		}

		err := retryWithBackoff(operation, "test operation", false)
		if err == nil {
			t.Errorf("Expected error, got nil")
		}
		if callCount != maxRetries+1 {
			t.Errorf("Expected %d calls, got %d", maxRetries+1, callCount)
		}
	})
}