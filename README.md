# README.md

# Hera Product Configurator Server

This project is a Go application that serves as a product configurator server. It uses the Chi router for handling HTTP requests and includes middleware for enhanced request processing. The application also connects to a Postgres database.

## Project Structure

```
hera-product-configurator-server
├── cmd
│   └── main.go          # Entry point of the Go application
├── Dockerfile           # Dockerfile for building the Go application image
├── docker-compose.yml    # Docker Compose configuration for services
└── README.md           # Project documentation
```

## Setup Instructions

1. **Clone the repository:**

   ```bash
   git clone https://github.com/yourusername/hera-product-configurator-server.git
   cd hera-product-configurator-server
   ```

2. **Build and run the application with Docker Compose:**

   Make sure you have Docker and Docker Compose installed. Then run:

   ```bash
   docker-compose up --build
   ```

3. **Access the application:**

   Once the services are up, you can access the application at `http://localhost:8080`.

## Usage

The application currently has a single route:

- `GET /`: Responds with "Hello, world!".

## Database Configuration

The application connects to a Postgres database. The database service is defined in the `docker-compose.yml` file. You can configure the database settings such as username, password, and database name in that file.

## Contributing

Feel free to submit issues or pull requests for any improvements or features you would like to see in this project.
