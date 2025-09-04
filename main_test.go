// Test file for GitHub CLI extension flag parsing and copying functionality  
// Tests the --source, --dest, --dry-run, --verbose flags and project copying logic

package main

import (
	"flag"
	"os"
	"testing"
)

func TestParseFlags(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedSource string
		expectedDest   string
		expectedDryRun bool
		expectedVerbose bool
		expectedQuiet  bool
	}{
		{
			name:           "Long form flags",
			args:           []string{"--source", "owner/repo/source-project", "--dest", "owner/repo/dest-project", "--dry-run", "--verbose"},
			expectedSource: "owner/repo/source-project",
			expectedDest:   "owner/repo/dest-project",
			expectedDryRun: true,
			expectedVerbose: true,
			expectedQuiet:  false,
		},
		{
			name:           "Short form flags",
			args:           []string{"-s", "owner/repo/source-project", "-d", "owner/repo/dest-project", "-v"},
			expectedSource: "owner/repo/source-project",
			expectedDest:   "owner/repo/dest-project",
			expectedDryRun: false,
			expectedVerbose: true,
			expectedQuiet:  false,
		},
		{
			name:           "Mixed form flags",
			args:           []string{"--source", "owner/repo/source-project", "-d", "owner/repo/dest-project", "--dry-run"},
			expectedSource: "owner/repo/source-project",
			expectedDest:   "owner/repo/dest-project",
			expectedDryRun: true,
			expectedVerbose: false,
			expectedQuiet:  false,
		},
		{
			name:           "No optional flags",
			args:           []string{"--source", "owner/repo/source-project", "--dest", "owner/repo/dest-project"},
			expectedSource: "owner/repo/source-project",
			expectedDest:   "owner/repo/dest-project",
			expectedDryRun: false,
			expectedVerbose: false,
			expectedQuiet:  false,
		},
		{
			name:           "Quiet flag",
			args:           []string{"--source", "owner/repo/source-project", "--dest", "owner/repo/dest-project", "--quiet"},
			expectedSource: "owner/repo/source-project",
			expectedDest:   "owner/repo/dest-project",
			expectedDryRun: false,
			expectedVerbose: false,
			expectedQuiet:  true,
		},
		{
			name:           "Project with spaces in name",
			args:           []string{"--source", "owner/repo/My Project Board", "--dest", "owner/repo/New Project Board"},
			expectedSource: "owner/repo/My Project Board",
			expectedDest:   "owner/repo/New Project Board",
			expectedDryRun: false,
			expectedVerbose: false,
			expectedQuiet:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset flag package state for each test
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
			
			// Save original args and restore after test
			originalArgs := os.Args
			os.Args = append([]string{"gh-copy_gh_project"}, tt.args...)
			defer func() { os.Args = originalArgs }()

			config := parseFlags()

			if config.Source != tt.expectedSource {
				t.Errorf("Source = %v, want %v", config.Source, tt.expectedSource)
			}
			if config.Dest != tt.expectedDest {
				t.Errorf("Dest = %v, want %v", config.Dest, tt.expectedDest)
			}
			if config.DryRun != tt.expectedDryRun {
				t.Errorf("DryRun = %v, want %v", config.DryRun, tt.expectedDryRun)
			}
			if config.Verbose != tt.expectedVerbose {
				t.Errorf("Verbose = %v, want %v", config.Verbose, tt.expectedVerbose)
			}
			if config.Quiet != tt.expectedQuiet {
				t.Errorf("Quiet = %v, want %v", config.Quiet, tt.expectedQuiet)
			}
		})
	}
}

func TestConfigStruct(t *testing.T) {
	config := &Config{
		Source:  "test/source",
		Dest:    "test/dest",
		DryRun:  true,
		Verbose: true,
	}

	if config.Source != "test/source" {
		t.Errorf("Source = %v, want test/source", config.Source)
	}
	if config.Dest != "test/dest" {
		t.Errorf("Dest = %v, want test/dest", config.Dest)
	}
	if !config.DryRun {
		t.Errorf("DryRun = %v, want true", config.DryRun)
	}
	if !config.Verbose {
		t.Errorf("Verbose = %v, want true", config.Verbose)
	}
}

func TestFlagDefaults(t *testing.T) {
	// Reset flag package state
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	
	// Save original args and restore after test
	originalArgs := os.Args
	os.Args = []string{"gh-copy_gh_project"}
	defer func() { os.Args = originalArgs }()

	config := parseFlags()

	// Test default values
	if config.Source != "" {
		t.Errorf("Source default = %v, want empty string", config.Source)
	}
	if config.Dest != "" {
		t.Errorf("Dest default = %v, want empty string", config.Dest)
	}
	if config.DryRun {
		t.Errorf("DryRun default = %v, want false", config.DryRun)
	}
	if config.Verbose {
		t.Errorf("Verbose default = %v, want false", config.Verbose)
	}
	if config.Quiet {
		t.Errorf("Quiet default = %v, want false", config.Quiet)
	}
}

func TestProjectIdentifierFormats(t *testing.T) {
	testCases := []struct {
		name       string
		identifier string
	}{
		{"Named format", "octocat/Hello-World/Sprint Planning"},
		{"Numbered format", "octocat/Hello-World#123"},
		{"Organization project", "@github/Q4 Planning"},
		{"User project", "@octocat/Personal Tasks"},
		{"Simple repo project", "owner/repo/project"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Reset flag package state
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
			
			// Save original args and restore after test
			originalArgs := os.Args
			os.Args = []string{"gh-copy_gh_project", "--source", tc.identifier, "--dest", "target/repo/project"}
			defer func() { os.Args = originalArgs }()

			config := parseFlags()

			if config.Source != tc.identifier {
				t.Errorf("Failed to parse %s format: got %v, want %v", tc.name, config.Source, tc.identifier)
			}
		})
	}
}