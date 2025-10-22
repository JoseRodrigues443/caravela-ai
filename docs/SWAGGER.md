# Swagger/OpenAPI Documentation

Caravela AI REST API is fully documented using Swagger/OpenAPI specifications.

## Accessing the Swagger UI

When the API server is running, you can access the Swagger UI at:

```
http://localhost:8765/swagger/index.html
```

The Swagger UI provides:
- **Interactive API documentation** - Browse all available endpoints
- **Request/Response schemas** - See typed data structures for all endpoints
- **Try it out** functionality - Test API endpoints directly from the browser
- **Full type definitions** - View complete schemas for Issues, Pull Requests, Work Items, Notifications, Messages, and Channels

## Available Documentation Formats

The API documentation is available in multiple formats:

- **HTML (Swagger UI)**: `http://localhost:8765/swagger/index.html`
- **JSON**: `http://localhost:8765/swagger/doc.json`
- **YAML**: Located at `docs/swagger/swagger.yaml`

## Generating Swagger Documentation

To regenerate the Swagger documentation after making changes to the API:

```bash
make swagger
```

This will:
1. Parse all API handler annotations
2. Extract type definitions from the codebase
3. Generate OpenAPI 3.0 specification files
4. Create Swagger UI assets

## API Documentation Structure

### Endpoints by Tag

- **Issues**: Query issues from integrated services (GitHub, Jira, etc.)
- **Pull Requests**: Access pull/merge requests
- **Work Items**: View work items and tasks
- **Notifications**: Get notifications from all services
- **Messages**: Query messages from chat platforms (Slack, etc.)
- **Channels**: List communication channels
- **System**: Health checks and statistics

### Response Types

All paginated endpoints return a consistent structure:

```json
{
  "data": [...],
  "limit": 50,
  "offset": 0,
  "count": 10
}
```

### Typed Data Models

All response objects are fully typed with:
- **GenericIssue**: Title, description, status, priority, author, assignees, labels, comments
- **GenericPullRequest**: All issue fields plus source/target branches, merge status, reviewers
- **GenericWorkItem**: Type, title, status, priority, assignees, due date
- **GenericNotification**: Type, title, content, read status
- **GenericMessage**: Content, author, channel, attachments, reactions
- **GenericChannel**: Name, description, privacy status, members
- **GenericUser**: Username, email, display name, avatar

## Adding New Endpoints

When adding new API endpoints:

1. **Add handler function** in `src/api/handlers.go`
2. **Add Swagger annotations** above the function:
   ```go
   // HandlerName handles GET /api/endpoint
   // @Summary Short description
   // @Description Longer description
   // @Tags CategoryName
   // @Accept json
   // @Produce json
   // @Param name query type false "Description"
   // @Success 200 {object} ResponseType
   // @Failure 500 {object} ErrorResponse
   // @Router /api/endpoint [get]
   func (h *Handler) HandlerName(w http.ResponseWriter, r *http.Request) {
       // ...
   }
   ```
3. **Regenerate docs**: `make swagger`
4. **Rebuild**: `make build`

## Swagger Annotations Reference

Common annotations used:

- `@Summary`: Brief description (appears in endpoint list)
- `@Description`: Detailed description
- `@Tags`: Group endpoints by category
- `@Accept`: Request content type
- `@Produce`: Response content type
- `@Param`: Query, path, or body parameters
- `@Success`: Successful response with type
- `@Failure`: Error responses
- `@Router`: Endpoint path and HTTP method

## Example: Querying Issues

Using the Swagger UI or direct API calls:

```bash
# Get first 10 issues
curl "http://localhost:8765/api/issues?limit=10&offset=0"

# Get a specific issue
curl "http://localhost:8765/api/issues/{issue-id}"
```

The response will match the `IssuesResponse` type defined in the Swagger documentation, which includes fully typed `GenericIssue` objects with all their nested properties.

## Benefits of Typed Swagger Documentation

1. **Type Safety**: Frontend developers can generate TypeScript types from the OpenAPI spec
2. **Auto-completion**: IDEs can provide auto-completion when working with API responses  
3. **Validation**: Request/response validation against the schema
4. **Testing**: Automated API testing based on the specification
5. **Documentation**: Always up-to-date API documentation
6. **Code Generation**: Generate client libraries in multiple languages

## Tools and Libraries

The Swagger integration uses:

- **swaggo/swag**: Go annotations to OpenAPI spec generator
- **swaggo/http-swagger**: Swagger UI HTTP handler for Go
- **OpenAPI 3.0**: Modern API specification standard

## Further Reading

- [Swagger Official Documentation](https://swagger.io/docs/)
- [OpenAPI Specification](https://swagger.io/specification/)
- [swaggo/swag Documentation](https://github.com/swaggo/swag)

