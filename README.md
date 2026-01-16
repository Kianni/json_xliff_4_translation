# JsonXliffLab

A teaching-grade localization tool that converts JSON to XLIFF 2.2 and back, with optional machine translation through the OpenAI API and support for external CAT tools (e.g., Trados).

## Features

- **JSON Path Discovery**: Automatically discovers translatable paths in JSON documents
- **XLIFF 2.2 Generation**: Creates standard XLIFF 2.2 files for translation
- **Machine Translation**: Pre-translate using OpenAI API
- **CAT Tool Integration**: Upload translated XLIFF files from CAT tools
- **JSON Reconstruction**: Reconstruct translated JSON from XLIFF files

## Tech Stack

- **Backend**: Go 1.21+ with chi router
- **Frontend**: HTML + htmx (no React/SPA)
- **Database**: PostgreSQL
- **Containerization**: Docker + docker-compose

## Quick Start

### Prerequisites

- Docker and docker-compose
- Go 1.21+ (for local development)

### Using Docker Compose

1. Clone the repository
2. (Optional) Create a `.env` file with your configuration:
   ```bash
   cp .env.example .env
   # Edit .env and add your OPENAI_API_KEY if you want to use MT features
   ```
3. Start the services:
   ```bash
   docker-compose up
   ```
4. Open your browser to `http://localhost:8080`

### Local Development

1. Start PostgreSQL (or use docker-compose for just the DB):
   ```bash
   docker-compose up db
   ```

2. Create a `.env` file (optional, but recommended):
   ```bash
   cp .env.example .env
   # Edit .env and set your DATABASE_URL and OPENAI_API_KEY
   ```
   The application will automatically load variables from `.env` if it exists.

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Run the application:
   ```bash
   go run ./cmd/jsonxlifflab
   ```

5. Open your browser to `http://localhost:8080`

## Usage

1. **Create a Job**: Go to `/jobs/new` and provide:
   - Source and target language codes (e.g., "en", "fi")
   - Source JSON document

2. **Configure Paths**: On the job detail page, select which JSON paths should be translated and optionally add tags for context.

3. **Generate XLIFF**: Click "Generate Source XLIFF" to create an XLIFF 2.2 file.

4. **Machine Translation** (optional): Click "Pre-translate with OpenAI" to get machine translations, then "Apply MT to JSON" to update the translated JSON.

5. **Upload Translated XLIFF**: Upload a translated XLIFF file from a CAT tool (e.g., Trados). The system will validate it and reconstruct the translated JSON.

6. **Download**: Download the translated JSON or any XLIFF files as needed.

## Project Structure

```
.
├── cmd/
│   └── jsonxlifflab/      # Main application entry point
├── internal/
│   ├── http/              # HTTP handlers and routing
│   ├── storage/           # Database access layer
│   ├── jsonmodel/         # JSON path discovery and manipulation
│   ├── xliff/             # XLIFF 2.2 generation and parsing
│   └── mt/                # Machine translation (OpenAI)
├── migrations/             # SQL migration files
├── templates/             # HTML templates
└── static/                # Static assets (optional)
```

## Environment Variables

- `DATABASE_URL`: PostgreSQL connection string (default: `postgres://app:app@localhost:5432/jsonxlifflab?sslmode=disable`)
- `OPENAI_API_KEY`: OpenAI API key for machine translation (optional)

## License

This is an educational project.
