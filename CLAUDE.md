# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a GitHub CLI extension written in Go that uses the `go-gh` library to interact with the GitHub API. The extension is named `gh-copy_gh_project` and currently contains basic functionality to authenticate and display the current user.

## Build & Development Commands

- **Build extension**: `go build -o gh-copy_gh_project main.go`
- **Run extension**: `./gh-copy_gh_project` or `gh copy_gh_project` (if installed as gh extension)
- **Install as gh extension**: `gh extension install .` (from project root)
- **Test Go code**: `go test ./...`
- **Update dependencies**: `go mod tidy`

## Architecture

- **Single-file architecture**: Core functionality is in `main.go`
- **GitHub API integration**: Uses `github.com/cli/go-gh/v2/pkg/api` for GitHub API calls
- **Extension structure**: Follows GitHub CLI extension conventions for precompiled Go extensions
- **Release automation**: GitHub Actions workflow handles building and releasing tagged versions using `cli/gh-extension-precompile`

## Key Dependencies

- `github.com/cli/go-gh/v2`: Official Go library for GitHub CLI extensions
- Go 1.23.2 minimum version required

## Extension Development Notes

- Extension binary name must match the repository name format (`gh-{extension-name}`)
- The `go-gh` library automatically handles GitHub authentication via gh CLI
- Use `api.DefaultRESTClient()` for authenticated GitHub API calls
- Release workflow automatically builds cross-platform binaries when tags starting with "v" are pushed