# Mini-Commerce gRPC Microservices

This project is a sample e-commerce application built with gRPC microservices. It consists of three services:

- **Auth Service:** Handles user registration, login, and authentication.
- **Orders Service:** Manages product orders.
- **Products Service:** Manages products.

## Technologies Used

- **Go:** The programming language used to build the microservices.
- **gRPC:** The RPC framework used for communication between the services.
- **gRPC-Gateway:** Used to expose gRPC services as a RESTful API.
- **MongoDB:** The database used to store data.
- **Docker:** Used to containerize the services for easy deployment.
- **Docker Compose:** Used to run the multi-container application.

## Getting Started

### Prerequisites

- Docker
- Docker Compose

### Running the Services

To run all the services, simply run the following command from the root directory:

```bash
docker-compose up
```

This will start all three services and the MongoDB database. The services will be available at the following addresses:

- **Auth Service:** `localhost:50051` (gRPC), `localhost:8080` (REST)
- **Orders Service:** `localhost:50052` (gRPC), `localhost:8081` (REST)
- **Products Service:** `localhost:50053` (gRPC), `localhost:8082` (REST)

## Services

Each service is located in its own directory. For more information about each service, please refer to the `README.md` file in the service's directory.
