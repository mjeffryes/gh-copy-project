# GitHub Project Copy Extension - Implementation Checklist

## Overview

The `gh-copy_gh_project` extension enables users to copy project items from one GitHub Projects v2 board to another, preserving field values where possible. This tool is designed to help teams migrate projects, duplicate project structures, or selectively copy items between related projects.

## Core Functionality

### Primary Use Cases
- [x] **Project Migration**: Move all items from an old project to a new project structure
- [x] **Template Duplication**: Copy a project template with sample items to create new project instances
- [x] **Cross-Team Synchronization**: Copy specific items between team projects while preserving context

### Key Features
- [ ] Bulk copy multiple items (copy all item types: PR, issue, draft)
- [x] Preserve field values where source and destination fields are compatible
- [x] Support for all GitHub Projects v2 field types (text, number, date, single-select, iteration, etc.)
- [ ] Automatic field mapping
- [x] Dry-run mode to preview changes before execution
- [x] Detailed logging and progress reporting


### Partially Implemented
- [x] Repository project resolution
- [ ] Organization/user project resolution
- [ ] Item copying (simulation only - not actual GraphQL mutations)
- [x] Field value extraction (text, number, date, single-select)

### Not Yet Implemented
- [ ] Actual item copying via GraphQL mutations
- [ ] Field value setting on destination items
- [ ] Advanced field types (user, repository, iteration, labels, milestones)
- [ ] Error recovery and retry mechanisms
- [ ] Additional project identifier formats (@org, @user)

## Command-Line Interface

```bash
# Copy all items from source project to destination project
gh copy_gh_project --source "owner/repo/project-name" --dest "owner/repo/new-project"
```

### Basic Usage Commands
- [ ] Copy all items from source project to destination project

### Required Parameters
- [x] `--source, -s`: Source project identifier (format: `owner/repo/project-name` or `project-number`)
- [x] `--dest, -d`: Destination project identifier (format: `owner/repo/project-name` or `project-number`)

### Optional Parameters
- [x] `--dry-run`: Preview what would be copied without making changes
- [x] `--verbose, -v`: Enable verbose logging
- [ ] `--quiet, -q`: Suppress non-error output

### Project Identifier Formats
- [x] **Named format**: `owner/repo/project-name` (e.g., `octocat/Hello-World/Sprint Planning`)
- [x] **Numbered format**: `owner/repo#123` (e.g., `octocat/Hello-World#123`)
- [ ] **Organization projects**: `@org/project-name` (e.g., `@github/Q4 Planning`)
- [ ] **User projects**: `@username/project-name` (e.g., `@octocat/Personal Tasks`)

## Field Mapping and Preservation Logic

### Automatic Field Mapping
- [x] **Exact name match**: Field names are identical (case-sensitive)
- [x] **Type compatibility**: Field types are the same or compatible
- [ ] **Value validity**: Source values are valid for the destination field

### Field Type Compatibility Matrix
- [x] Text → Text: Direct copy
- [x] Number → Text: Numbers can be converted to text
- [x] Date → Text: Dates can be converted to ISO string
- [ ] Single Select → Single Select: Options must exist in destination
- [ ] Single Select → Text: Convert to text representation
- [ ] User → User: User must have access to destination project
- [ ] User → Text: User login as text
- [ ] Repository → Repository: Repository must be accessible
- [ ] Repository → Text: Repository name as text
- [ ] Iteration → Iteration: Iteration must exist in destination project
- [ ] Iteration → Text: Iteration name as text
- [ ] Label → Label: Labels must exist in destination repository
- [ ] Label → Text: Label name as text
- [ ] Milestone → Milestone: Milestones must exist in destination repository
- [ ] Milestone → Text: Milestone title as text

## API Integration

### GraphQL Operations
- [x] **Project Discovery**: Query projects by name or number
- [x] **Item Retrieval**: Fetch project items with field values
- [x] **Field Schema**: Retrieve field definitions and options
- [ ] **Item Creation**: Add items to destination project
- [ ] **Field Updates**: Set field values on copied items

### Required Permissions
- [x] `project:read` - Read source project data
- [ ] `project:write` - Write to destination project
- [x] `repo:read` - Access repository metadata (for repo-scoped projects)
- [ ] `org:read` - Access organization projects (if applicable)

## Error Handling and Edge Cases

### Common Error Scenarios

1. **Permission Errors**
   - [ ] Insufficient permissions on source or destination project
   - [ ] Project not accessible to authenticated user
   - [ ] Repository or organization access denied

2. **Field Compatibility Errors**
   - [ ] Destination field doesn't exist
   - [ ] Field types incompatible (e.g., trying to copy text to number field)
   - [ ] Invalid field values (e.g., non-existent single-select option)

3. **Item Reference Errors**
   - [ ] Source item no longer exists
   - [ ] Item already exists in destination project (Warn only)
   - [ ] Referenced issues/PRs not accessible

4. **Rate Limiting**
   - [ ] GitHub API rate limit exceeded
   - [ ] Automatic retry with exponential backoff

### Error Recovery
- [ ] **Partial failure handling**: Continue copying other items when individual items fail
- [ ] **Resume functionality**: Resume interrupted copy operations
- [x] **Detailed error reporting**: Log specific failures with actionable error messages

## Output and Logging

### Success Output

- [x] Basic success/failure reporting
- [ ] Field mapping preservation count
- [ ] Skipped fields due to compatibility issues
- [ ] Detailed field compatibility warnings

Example:
```
✓ Copied 15 items from "Sprint Planning" to "Q4 Sprint"
✓ Preserved 8 field mappings
⚠ Skipped 2 fields due to compatibility issues
   - "Custom Priority" field not found in destination
   - "Team Assignment" field type mismatch
```

### Verbose Logging

- [x] Authentication status
- [x] Project resolution logging
- [x] Item retrieval progress
- [ ] Field compatibility analysis logging
- [ ] Individual item copy progress
- [ ] Field value setting details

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

## Implementation Details

### Performance Considerations
- [ ] **Batch operations**: Group API calls where possible to minimize requests
- [x] **Caching**: Cache project schemas and field definitions
- [x] **Progress tracking**: Show progress for large copy operations

### Testing Strategy
- [x] **Unit tests**: Test field mapping logic and API interactions
- [ ] **Integration tests**: Test with real GitHub projects (using test repositories)
  - [ ] Create a new source and destination project in this repository
  - [ ] Add test data to the source project
  - [ ] Test copying items from the source project to the destination
  - [ ] cleanup the test projects when done
- [x] **Error simulation**: Test error handling scenarios

## Security Considerations
- [x] **Token handling**: Secure handling of GitHub authentication tokens
