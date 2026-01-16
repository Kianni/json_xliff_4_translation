# Setup Instructions

## Option 1: Using Docker (Recommended - No Go Installation Needed)

If you have Docker and docker-compose installed, this is the easiest way to run the application:

1. **Create a `.env` file** (optional, for OpenAI API key):
   ```bash
   cp .env.example .env
   # Edit .env and add your OPENAI_API_KEY if needed
   ```

2. **Start the application**:
   ```bash
   docker-compose up
   ```

3. **Access the application**:
   Open your browser to `http://localhost:8080`

The Docker setup will:
- Build the Go application automatically
- Start PostgreSQL
- Run database migrations
- Start the web server

## Option 2: Install Go and Run Locally

If you want to develop locally, install Go:

### Install Go in WSL (Ubuntu)

1. **Install Go** (choose one method):

   **Method A: Using snap (recommended for latest version)**:
   ```bash
   sudo snap install go --classic
   ```

   **Method B: Using apt (Ubuntu package)**:
   ```bash
   sudo apt update
   sudo apt install golang-go
   ```

2. **Verify installation**:
   ```bash
   go version
   ```

3. **Set up your workspace** (if needed):
   ```bash
   export GOPATH=$HOME/go
   export PATH=$PATH:$GOPATH/bin
   ```

4. **Install dependencies**:
   ```bash
   cd ~/json_xliff_lab
   go mod download
   ```

5. **Start PostgreSQL** (using Docker or install locally):
   ```bash
   # Using Docker for just the database:
   docker-compose up db -d
   ```

6. **Create `.env` file**:
   ```bash
   cp .env.example .env
   # Edit .env with your settings
   ```

7. **Run the application**:
   ```bash
   go run ./cmd/jsonxlifflab
   ```

8. **Access the application**:
   Open your browser to `http://localhost:8080`

## Troubleshooting

### If Docker is not installed in WSL:

Install Docker in WSL:
```bash
# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Add your user to docker group
sudo usermod -aG docker $USER

# Install docker-compose
sudo apt install docker-compose-plugin

# Log out and back in, or run:
newgrp docker
```

### If you get "permission denied" errors with Docker:

```bash
sudo chmod 666 /var/run/docker.sock
# Or add your user to docker group (see above)
```
