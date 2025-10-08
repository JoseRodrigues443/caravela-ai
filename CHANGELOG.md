# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Added

- **Dry Run Mode**: Added support for dry-run mode across all integrations
  - Integrations can now be run with fake data for testing purposes
  - Integrated `go-faker/faker/v4` library for generating realistic fake data
  - Added `SetDryRun(bool)` method to the Integration interface
  
- **CLI Commands**:
  - `register` command: Register new service integrations via CLI
    - Supports configuration via JSON string or file
    - Supports GitHub, Slack, and Jira integrations
  - `run` command: Execute data collection pipelines
    - `--dry-run` flag for testing with fake data
    - `--timeout` flag for customizing execution timeout
    
- **Fake Data Generator**: Created `src/integrations/faker` package
  - Generates fake users, issues, pull requests, work items, notifications, messages, and channels
  - Provides realistic test data for all integration types
  
- **Integration Updates**:
  - GitHub integration now supports dry-run mode
  - Slack integration now supports dry-run mode
  - Jira integration now supports dry-run mode
  - All integrations implement the full Integration interface

### Changed

- Updated Integration interface to include `SetDryRun(bool)` method
- Modified `ExecutePipelines` in service manager to accept `dryRun` parameter
- Renamed internal notification methods to avoid conflicts:
  - `SlackIntegration.GetNotifications` → `SlackIntegration.GetSlackNotifications`
  - `JiraIntegration.GetNotifications` → `JiraIntegration.GetJiraNotifications`
- Updated CLI root command name from "myproject" to "caravela-ai"
- Improved CLI help text and examples

### Fixed

- Fixed integration interface implementation for Slack and Jira
- Fixed database initialization in CLI commands (now requires master password)
- Fixed service config storage (now uses []byte instead of string)

## [0.1.0] - Initial Release

### Added
- Initial project structure
- GitHub integration
- Slack integration  
- Jira integration
- Service manager for pipeline execution
- SQLite database backend
- Credential management with encryption
