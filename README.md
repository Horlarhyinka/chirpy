# Chirpy

A Twitter-like social media API built with Go, PostgreSQL, and modern web technologies. Chirpy allows users to create accounts, post short messages (chirps), and interact with a clean REST API.

## Features

- **User Management**: User registration, authentication, and profile updates
- **Chirp System**: Create, read, and delete short messages
- **Authentication**: JWT-based authentication with refresh tokens
- **Premium Features**: Chirpy Red subscription system
- **Database**: PostgreSQL with SQLC for type-safe queries
- **Webhooks**: Integration support for external services
- **Admin Panel**: Metrics and administration interface

## Tech Stack

- **Backend**: Go 1.22.2
- **Database**: PostgreSQL
- **Query Builder**: SQLC for type-safe SQL
- **Authentication**: JWT tokens with Argon2 password hashing
- **Environment**: dotenv for configuration
- **Database Migrations**: Goose (inferred from schema structure)

## Project Structure

```
chirpy/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── sqlc.yaml              # SQLC configuration
├── .env                   # Environment variables
├── admin/                 # Admin interface
│   └── metrics.html       # Metrics dashboard
├── assets/                # Static assets
│   └── logo.png          # Application logo
├── internal/              # Internal packages
│   ├── auth/             # Authentication logic
│   ├── chirp/            # Chirp business logic
│   ├── config/           # Application configuration
│   ├── database/         # Generated SQLC code
│   ├── router/           # HTTP routing
│   ├── util/             # Utility functions
│   └── webhook/          # Webhook handlers
└── sql/                  # Database files
    ├── queries/          # SQL queries
    └── schema/           # Database migrations
```

## Getting Started

### Prerequisites

- Go 1.22.2 or later
- PostgreSQL database
- SQLC (for regenerating database code)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/Horlarhyinka/chirpy.git
cd chirpy
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your database URL and other configuration
```

4. Set up the database:
```bash
# Run migrations (using your preferred migration tool)
# The schema files are in sql/schema/
```

5. Generate SQLC code (if needed):
```bash
sqlc generate
```

6. Run the application:
```bash
go run main.go
```

The server will start on port 8080.

## Environment Variables

Create a `.env` file with the following variables:

```env
DB_URL=postgres://username:password@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev
JWT_SECRET=your-jwt-secret-key
```

## API Endpoints

### Authentication
- `POST /api/users` - Register a new user
- `POST /api/login` - User login
- `POST /api/refresh` - Refresh JWT token
- `POST /api/revoke` - Revoke refresh token

### Users
- `GET /api/users/{id}` - Get user by ID
- `PUT /api/users` - Update user profile

### Chirps
- `GET /api/chirps` - Get all chirps (with pagination)
- `POST /api/chirps` - Create a new chirp
- `GET /api/chirps/{id}` - Get chirp by ID
- `DELETE /api/chirps/{id}` - Delete a chirp

### Admin
- `GET /admin/metrics` - View application metrics

## Database Schema

### Users Table
- `id` (UUID, Primary Key)
- `email` (Text, Unique)
- `hashed_password` (Text)
- `is_chirpy_red` (Boolean)
- `created_at`, `updated_at` (Timestamps)

### Chirps Table
- `id` (UUID, Primary Key)
- `body` (Text)
- `user_id` (UUID, Foreign Key)
- `created_at`, `updated_at` (Timestamps)

### Refresh Tokens Table
- Token management for JWT authentication

## Development

### Running Tests
```bash
go test ./...
```

### Code Generation
If you modify SQL queries or schema:
```bash
sqlc generate
```

### Database Migrations
Use your preferred migration tool with the files in `sql/schema/`.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is open source. Please check the repository for license details.

## Support

For questions or issues, please open an issue on the GitHub repository.