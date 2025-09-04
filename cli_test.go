// Integration tests for CLI behavior and output
// Tests the complete command-line interface functionality

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCLIWithValidFlags(t *testing.T) {
	// Build the binary first
	binary := buildTestBinary(t)
	defer os.Remove(binary)

	testCases := []struct {
		name     string
		args     []string
		wantExit int
		wantOut  []string
		wantErr  []string
	}{
		{
			name:     "Valid flags with dry run - expect GraphQL error",
			args:     []string{"--source", "owner/repo/source", "--dest", "owner/repo/dest", "--dry-run"},
			wantExit: 1, // Will fail due to invalid repo, but that's expected
			wantErr:  []string{"failed to resolve source project"},
		},
		{
			name:     "Valid flags with verbose - expect GraphQL error",
			args:     []string{"--source", "owner/repo/source", "--dest", "owner/repo/dest", "--verbose"},
			wantExit: 1, // Will fail due to invalid repo, but that's expected
			wantErr:  []string{"failed to resolve source project"},
		},
		{
			name:     "Valid flags with both dry-run and verbose",
			args:     []string{"--source", "owner/repo/source", "--dest", "owner/repo/dest", "--dry-run", "--verbose"},
			wantExit: 1, // Will fail due to invalid repo, but that's expected
			wantOut:  []string{"[INFO] Dry run mode enabled", "[INFO] Starting copy operation"},
		},
		{
			name:     "Short form flags",
			args:     []string{"-s", "owner/repo/source", "-d", "owner/repo/dest", "-v"},
			wantExit: 1, // Will fail due to invalid repo, but that's expected
			wantOut:  []string{"[INFO] Starting gh-copy_gh_project"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			output, err := cmd.CombinedOutput()
			
			exitCode := 0
			if err != nil {
				if exitError, ok := err.(*exec.ExitError); ok {
					exitCode = exitError.ExitCode()
				}
			}

			if exitCode != tc.wantExit {
				t.Errorf("Exit code = %d, want %d", exitCode, tc.wantExit)
				t.Errorf("Output: %s", string(output))
			}

			outputStr := string(output)
			for _, expected := range tc.wantOut {
				if !strings.Contains(outputStr, expected) {
					t.Errorf("Output does not contain expected string: %q\nActual output: %s", expected, outputStr)
				}
			}
			
			for _, expectedErr := range tc.wantErr {
				if !strings.Contains(outputStr, expectedErr) {
					t.Errorf("Output does not contain expected error: %q\nActual output: %s", expectedErr, outputStr)
				}
			}
		})
	}
}

func TestCLIWithMissingRequiredFlags(t *testing.T) {
	// Build the binary first
	binary := buildTestBinary(t)
	defer os.Remove(binary)

	testCases := []struct {
		name     string
		args     []string
		wantExit int
		wantErr  []string
	}{
		{
			name:     "Missing source flag",
			args:     []string{"--dest", "owner/repo/dest"},
			wantExit: 1,
			wantErr:  []string{"Error: --source flag is required"},
		},
		{
			name:     "Missing dest flag",
			args:     []string{"--source", "owner/repo/source"},
			wantExit: 1,
			wantErr:  []string{"Error: --dest flag is required"},
		},
		{
			name:     "Missing both flags",
			args:     []string{},
			wantExit: 1,
			wantErr:  []string{"Error: --source flag is required"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			output, err := cmd.CombinedOutput()
			
			exitCode := 0
			if err != nil {
				if exitError, ok := err.(*exec.ExitError); ok {
					exitCode = exitError.ExitCode()
				}
			}

			if exitCode != tc.wantExit {
				t.Errorf("Exit code = %d, want %d", exitCode, tc.wantExit)
			}

			outputStr := string(output)
			for _, expected := range tc.wantErr {
				if !strings.Contains(outputStr, expected) {
					t.Errorf("Output does not contain expected error: %q\nActual output: %s", expected, outputStr)
				}
			}
		})
	}
}

func TestCLIHelp(t *testing.T) {
	// Build the binary first
	binary := buildTestBinary(t)
	defer os.Remove(binary)

	cmd := exec.Command(binary, "--help")
	output, err := cmd.CombinedOutput()
	
	// --help should exit with code 0 for most CLI tools, but flag package exits with 2
	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		}
	}

	// Accept either 0 or 2 as valid exit codes for help
	if exitCode != 0 && exitCode != 2 {
		t.Errorf("Help exit code = %d, want 0 or 2", exitCode)
	}

	outputStr := string(output)
	expectedHelpContent := []string{
		"Usage:",
		"Copy project items from one GitHub Projects v2 board to another",
		"--source, -s",
		"--dest, -d",
		"--dry-run",
		"--verbose, -v",
		"Examples:",
	}

	for _, expected := range expectedHelpContent {
		if !strings.Contains(outputStr, expected) {
			t.Errorf("Help output does not contain expected content: %q\nActual output: %s", expected, outputStr)
		}
	}
}

func TestVerboseLogging(t *testing.T) {
	// Build the binary first
	binary := buildTestBinary(t)
	defer os.Remove(binary)

	// Use a proper format that should be accepted by the parser
	cmd := exec.Command(binary, "--source", "owner/repo/test-source", "--dest", "owner/repo/test-dest", "--verbose")
	output, _ := cmd.CombinedOutput()
	
	outputStr := string(output)
	
	// We expect this to fail due to non-existent repos, but check verbose logging works
	if !strings.Contains(outputStr, "Error authenticating with GitHub") &&
	   !strings.Contains(outputStr, "failed to resolve source project") {
		t.Errorf("Expected either auth error or project resolution error, but got: %s", outputStr)
	}

	verboseContent := []string{
		"[INFO]",
		"Starting gh-copy_gh_project",
		"source: owner/repo/test-source",
		"dest: owner/repo/test-dest",
	}

	for _, expected := range verboseContent {
		if !strings.Contains(outputStr, expected) {
			t.Errorf("Verbose output does not contain expected content: %q\nActual output: %s", expected, outputStr)
		}
	}
}

// Helper function to build the test binary
func buildTestBinary(t *testing.T) string {
	tmpDir := t.TempDir()
	binary := fmt.Sprintf("%s/gh-copy_gh_project-test", tmpDir)
	
	cmd := exec.Command("go", "build", "-o", binary, ".")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to build test binary: %v\nOutput: %s", err, string(output))
	}
	
	return binary
}

// Helper function to capture stdout/stderr
func captureOutput(f func()) (string, string) {
	oldStdout := os.Stdout
	oldStderr := os.Stderr
	
	// Create pipes
	stdoutR, stdoutW, _ := os.Pipe()
	stderrR, stderrW, _ := os.Pipe()
	
	// Replace stdout/stderr
	os.Stdout = stdoutW
	os.Stderr = stderrW
	
	// Capture output in goroutines
	var stdoutBuf, stderrBuf bytes.Buffer
	
	stdoutDone := make(chan bool)
	stderrDone := make(chan bool)
	
	go func() {
		io.Copy(&stdoutBuf, stdoutR)
		stdoutDone <- true
	}()
	
	go func() {
		io.Copy(&stderrBuf, stderrR)
		stderrDone <- true
	}()
	
	// Run the function
	f()
	
	// Close writers and wait for readers
	stdoutW.Close()
	stderrW.Close()
	<-stdoutDone
	<-stderrDone
	
	// Restore original stdout/stderr
	os.Stdout = oldStdout
	os.Stderr = oldStderr
	
	return stdoutBuf.String(), stderrBuf.String()
}

func TestDryRunOutput(t *testing.T) {
	// Build the binary first
	binary := buildTestBinary(t)
	defer os.Remove(binary)

	// Use a proper format that should be accepted by the parser  
	cmd := exec.Command(binary, "--source", "owner/repo/test-source", "--dest", "owner/repo/test-dest", "--dry-run")
	output, _ := cmd.CombinedOutput()
	
	outputStr := string(output)
	
	// We expect this to fail due to non-existent repos, but the important thing is
	// that it attempts the dry run flow (which would happen after project resolution)
	if !strings.Contains(outputStr, "Error authenticating with GitHub") &&
	   !strings.Contains(outputStr, "failed to resolve source project") {
		t.Errorf("Expected either auth error or project resolution error, but got: %s", outputStr)
	}

	// The main thing we're testing is that it doesn't crash on dry-run flag
	// Project resolution will fail but that's expected with test data
}