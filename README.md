# Desktop Mock CRUD API (Go Version)

This project is a mock CRUD API for managing user data, originally built in Java/Spring and now migrated to Go. It provides basic functionalities like creating, reading, updating, and deleting user records.

## Tech Stack

- **Language**: Go
- **Web Framework**: Chi
- **Logging**: Zerolog
- **Configuration**: Viper
- **Database**: MySQL

## Prerequisites

- Go 1.23
- MySQL Database

## Getting Started

### Installation and Setup

1. **Install Dependencies**

   ```sh
   go mod download && go mod tidy
   ```

2. **Environment Variables**

   Ensure the following environment variables are set:

   ```sh
   export DATABASE_URL="your_database_url_here"
   export PORT="8080"
   ```

3. **Build and Run**

   ```sh
   go build -o bin/server ./cmd/server/main.go
   ./bin/server
   ```

   The server will listen on port 8080.

### Docker Compose (Optional)

If you prefer using Docker Compose, ensure you have Docker installed and then run:

```sh
 docker-compose up
```

This will start both the application and the MySQL database.

## Running Tests

Run the following command to execute the unit tests:

```sh
 go test ./...
```

## Environment Variables

| Variable Name | Description                    |
|---------------|--------------------------------|
| `DATABASE_URL` | URL for the MySQL database     |
| `PORT`         | Port number for the server     |

## Architecture Overview

- **cmd/api/user_controller.go**: Contains the controller logic for handling user-related API requests.
- **cmd/main.go**: Entry point for the application, responsible for setting up the server and routes.
- **cmd/server/main.go**: Main server setup and initialization.
- **cmd/server/router.go**: Defines the routes and middleware for the server.
- **internal/config/config.go**: Handles configuration loading using Viper.
- **pkg/error/user_not_found.go**: Custom error handling for user not found scenarios.
- **pkg/handler/error_handler.go**: Error handling middleware.
- **pkg/model/error_message.go**: Model for error messages.
- **pkg/model/user.go**: User model definition.
- **pkg/repository/user_repository.go**: Repository layer for user data access.
- **pkg/service/user_service.go**: Service layer for user business logic.
- **pkg/service/user_service_imp.go**: Implementation of the user service.

## Migration Notes

- The application now runs on Go and uses the Chi router instead of Spring Boot and Thymeleaf.
  - **Reason**: Spring Boot and Thymeleaf are specific to Java, while Go has different frameworks like Chi.
- Configuration is now handled via environment variables or a configuration package in Go instead of `application.properties`.
  - **Reason**: Java applications often use properties files for configuration, whereas Go applications typically use environment variables or dedicated configuration packages.
- Logging is done using Zerolog/Zap instead of Spring Boot's logging.
  - **Reason**: Inferred from the choice of logging library in Go.

## Known Limitations

- The project currently fails to build and pass tests. No behavior comparison has been performed against the original Java version.

## Manual Review Required

The following modules require manual review due to low confidence in their migration:

- `pkg/model/user.go`
- `cmd/server/main.go`
- `pkg/model/error_message.go`
- `pkg/repository/user_repository.go`
- `pkg/service/user_service.go`
- `pkg/service/user_service_imp.go`