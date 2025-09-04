# GitHub Project Copy Extension - Implementation Checklist

Based on the spec.md requirements and current code implementation.

## Core Functionality

### Primary Use Cases
- [ ] **Archive and Reorganization**: Selectively copy items based on filters (status, assignee, labels, etc.)

### Key Features
- [ ] Copy individual items
- [ ] Flexible field mapping with automatic and manual mapping options

## Command-Line Interface

### Basic Usage Commands
- [ ] Copy specific items by ID
- [ ] Copy with field mapping file

### Optional Parameters
- [ ] `--items, -i`: Comma-separated list of item IDs to copy (if not specified, copies all items)
- [ ] `--field-map, -f`: Path to JSON file containing field mapping configuration
- [ ] `--include-drafts`: Include draft items in the copy operation (default: false)
- [ ] `--filter`: Filter items by field values (e.g., `--filter "Status=In Progress,Assignee=@me"`)
- [ ] `--exclude`: Exclude items matching criteria (e.g., `--exclude "Status=Done"`)
- [ ] `--auto-map`: Automatically map fields with matching names and types (default: true)
- [ ] `--preserve-order`: Maintain the same item order in the destination project
- [ ] `--quiet, -q`: Suppress non-error output

## Field Mapping and Preservation Logic

- [ ] **Value validity**: Source values are valid for the destination field

### Field Mapping Configuration
- [ ] JSON configuration file for custom field mapping
- [ ] Direct mapping: Map source field to different destination field name
- [ ] Null mapping: Skip field (set to `null` in mapping config)
- [ ] Default values: Set default values for destination fields when source is empty
- [ ] Value transformations: Transform specific values during copy

## API Integration

## Error Handling and Edge Cases

### Common Error Scenarios
- [x] **Permission Errors**: Insufficient permissions on source or destination project
- [ ] **Project not accessible to authenticated user**
- [ ] **Repository or organization access denied**
- [ ] **Field Compatibility Errors**: Destination field doesn't exist
- [ ] **Field types incompatible** (e.g., trying to copy text to number field)
- [ ] **Invalid field values** (e.g., non-existent single-select option)
- [ ] **Item Reference Errors**: Source item no longer exists
- [ ] **Item already exists in destination project**
- [ ] **Referenced issues/PRs not accessible**
- [ ] **Rate Limiting**: GitHub API rate limit exceeded
- [ ] **Automatic retry with exponential backoff**

### Error Recovery
- [ ] **Rollback option**: Ability to remove partially copied items on critical failure

## Configuration Files

### Field Mapping File Format
- [ ] JSON configuration file support
- [ ] Version specification
- [ ] Field mappings section
- [ ] Default values section
- [ ] Value transformations section
- [ ] Options section (skip_empty_fields, create_missing_options, preserve_item_order)

## Implementation Details

### Performance Considerations
- [ ] **Batch operations**: Group API calls where possible to minimize requests
- [ ] **Parallel processing**: Copy multiple items concurrently (with rate limit respect)

### Future Enhancements
- [ ] **Interactive mode**: CLI prompts for field mapping decisions
- [ ] **Selective sync**: Two-way synchronization with conflict resolution
- [ ] **Export/import**: Export project data to/from JSON for backup/restore

## Security Considerations
- [ ] **Input validation**: Sanitize all user inputs and API responses
- [ ] **Permission verification**: Verify permissions before attempting operations
- [ ] **Audit logging**: Log all operations for security and compliance tracking

## Current Implementation Status

### Not Yet Implemented
- [ ] Item filtering (--items, --filter, --exclude flags)
- [ ] Field mapping configuration files
- [ ] Error recovery and retry mechanisms
- [ ] Performance optimizations (batching, parallel processing)

### Testing Status
- [ ] End-to-end tests with real GitHub API calls
- [ ] Error scenario testing
# GitHub Project Copy Extension Specification

## Overview

The `gh-copy_gh_project` extension enables users to copy project items from one GitHub Projects v2 board to another, preserving field values where possible. This tool is designed to help teams migrate projects, duplicate project structures, or selectively copy items between related projects.

## Core Functionality

### Primary Use Cases

1. **Project Migration**: Move all items from an old project to a new project structure
2. **Template Duplication**: Copy a project template with sample items to create new project instances
3. **Cross-Team Synchronization**: Copy specific items between team projects while preserving context
4. **Archive and Reorganization**: Selectively copy items based on filters (status, assignee, labels, etc.)

### Key Features

- Copy individual items or bulk copy multiple items
- Preserve field values where source and destination fields are compatible
- Support for all GitHub Projects v2 field types (text, number, date, single-select, iteration, etc.)
- Flexible field mapping with automatic and manual mapping options
- Dry-run mode to preview changes before execution
- Detailed logging and progress reporting

## Command-Line Interface

### Basic Usage

```bash
# Copy all items from source project to destination project
gh copy_gh_project --source "owner/repo/project-name" --dest "owner/repo/new-project"

# Copy specific items by ID
gh copy_gh_project --source "owner/repo/project-name" --dest "owner/repo/new-project" --items "item1,item2,item3"

# Copy with field mapping file
gh copy_gh_project --source "owner/repo/project-name" --dest "owner/repo/new-project" --field-map "mapping.json"
```

### Command Options

#### Required Parameters

- `--source, -s`: Source project identifier (format: `owner/repo/project-name` or `project-number`)
- `--dest, -d`: Destination project identifier (format: `owner/repo/project-name` or `project-number`)

#### Optional Parameters

- `--items, -i`: Comma-separated list of item IDs to copy (if not specified, copies all items)
- `--field-map, -f`: Path to JSON file containing field mapping configuration
- `--dry-run`: Preview what would be copied without making changes
- `--include-drafts`: Include draft items in the copy operation (default: false)
- `--filter`: Filter items by field values (e.g., `--filter "Status=In Progress,Assignee=@me"`)
- `--exclude`: Exclude items matching criteria (e.g., `--exclude "Status=Done"`)
- `--auto-map`: Automatically map fields with matching names and types (default: true)
- `--preserve-order`: Maintain the same item order in the destination project
- `--verbose, -v`: Enable verbose logging
- `--quiet, -q`: Suppress non-error output

### Project Identifier Formats

Projects can be identified using:
1. **Named format**: `owner/repo/project-name` (e.g., `octocat/Hello-World/Sprint Planning`)
2. **Numbered format**: `owner/repo#123` (e.g., `octocat/Hello-World#123`)
3. **Organization projects**: `@org/project-name` (e.g., `@github/Q4 Planning`)
4. **User projects**: `@username/project-name` (e.g., `@octocat/Personal Tasks`)

## Field Mapping and Preservation Logic

### Automatic Field Mapping

The extension automatically maps fields between source and destination projects when:

1. **Exact name match**: Field names are identical (case-sensitive)
2. **Type compatibility**: Field types are the same or compatible
3. **Value validity**: Source values are valid for the destination field

### Field Type Compatibility Matrix

| Source Type | Compatible Destination Types | Notes |
|-------------|------------------------------|-------|
| Text | Text | Direct copy |
| Number | Number, Text | Numbers can be converted to text |
| Date | Date, Text | Dates can be converted to ISO string |
| Single Select | Single Select, Text | Options must exist in destination |
| User | User, Text | User must have access to destination project |
| Repository | Repository, Text | Repository must be accessible |
| Iteration | Iteration, Text | Iteration must exist in destination project |
| Label | Label, Text | Labels must exist in destination repository |
| Milestone | Milestone, Text | Milestones must exist in destination repository |

### Field Mapping Configuration

Users can provide a JSON configuration file for custom field mapping:

```json
{
  "mappings": {
    "Priority": "Importance Level",
    "Team Lead": "Assigned To",
    "Sprint": null
  },
  "defaults": {
    "Status": "Backlog",
    "Priority": "Medium"
  },
  "transformations": {
    "Priority": {
      "High": "Critical",
      "Medium": "Normal",
      "Low": "Minor"
    }
  }
}
```

### Mapping Rules

1. **Direct mapping**: Map source field to different destination field name
2. **Null mapping**: Skip field (set to `null` in mapping config)
3. **Default values**: Set default values for destination fields when source is empty
4. **Value transformations**: Transform specific values during copy (useful for different option sets)

## API Integration

### GraphQL Operations

The extension uses GitHub's GraphQL API v4 for all operations:

1. **Project Discovery**: Query projects by name or number
2. **Item Retrieval**: Fetch project items with field values
3. **Field Schema**: Retrieve field definitions and options
4. **Item Creation**: Add items to destination project
5. **Field Updates**: Set field values on copied items

### Required Permissions

- `project:read` - Read source project data
- `project:write` - Write to destination project
- `repo:read` - Access repository metadata (for repo-scoped projects)
- `org:read` - Access organization projects (if applicable)

## Error Handling and Edge Cases

### Common Error Scenarios

1. **Permission Errors**
   - Insufficient permissions on source or destination project
   - Project not accessible to authenticated user
   - Repository or organization access denied

2. **Field Compatibility Errors**
   - Destination field doesn't exist
   - Field types incompatible (e.g., trying to copy text to number field)
   - Invalid field values (e.g., non-existent single-select option)

3. **Item Reference Errors**
   - Source item no longer exists
   - Item already exists in destination project
   - Referenced issues/PRs not accessible

4. **Rate Limiting**
   - GitHub API rate limit exceeded
   - Automatic retry with exponential backoff

### Error Recovery

- **Partial failure handling**: Continue copying other items when individual items fail
- **Rollback option**: Ability to remove partially copied items on critical failure
- **Resume functionality**: Resume interrupted copy operations
- **Detailed error reporting**: Log specific failures with actionable error messages

## Output and Logging

### Success Output

```
✓ Copied 15 items from "Sprint Planning" to "Q4 Sprint"
✓ Preserved 8 field mappings
⚠ Skipped 2 fields due to compatibility issues
   - "Custom Priority" field not found in destination
   - "Team Assignment" field type mismatch
```

### Verbose Logging

```
[INFO] Authenticating with GitHub API...
[INFO] Resolving source project: octocat/repo/Sprint Planning
[INFO] Found project ID: PVT_kwDOABCD123
[INFO] Resolving destination project: octocat/repo/Q4 Sprint
[INFO] Found project ID: PVT_kwDOEFGH456
[INFO] Retrieving source project items... (15 items found)
[INFO] Analyzing field compatibility...
[INFO] Creating field mapping: Priority -> Importance (Single Select)
[WARN] Skipping field: Custom Field (not found in destination)
[INFO] Copying item 1/15: "Implement user authentication"
[INFO] Setting field values: Status=In Progress, Priority=High, Assignee=@octocat
[SUCCESS] Item copied successfully
...
```

## Configuration Files

### Field Mapping File Format

```json
{
  "version": "1.0",
  "mappings": {
    "source_field_name": "destination_field_name",
    "old_priority": "new_priority",
    "skip_this_field": null
  },
  "defaults": {
    "destination_field": "default_value"
  },
  "transformations": {
    "priority_field": {
      "1": "Low",
      "2": "Medium",
      "3": "High"
    }
  },
  "options": {
    "skip_empty_fields": true,
    "create_missing_options": false,
    "preserve_item_order": true
  }
}
```

## Implementation Notes

### Performance Considerations

- **Batch operations**: Group API calls where possible to minimize requests
- **Parallel processing**: Copy multiple items concurrently (with rate limit respect)
- **Caching**: Cache project schemas and field definitions
- **Progress tracking**: Show progress for large copy operations

### Testing Strategy

- **Unit tests**: Test field mapping logic and API interactions
- **Integration tests**: Test with real GitHub projects (using test repositories)
- **Error simulation**: Test error handling scenarios

### Future Enhancements

- **Interactive mode**: CLI prompts for field mapping decisions
- **Selective sync**: Two-way synchronization with conflict resolution
- **Export/import**: Export project data to/from JSON for backup/restore

## Security Considerations

- **Token handling**: Secure storage and handling of GitHub authentication tokens
- **Input validation**: Sanitize all user inputs and API responses
- **Permission verification**: Verify permissions before attempting operations
- **Audit logging**: Log all operations for security and compliance tracking
