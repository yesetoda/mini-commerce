# Auth Service

This service handles user registration, login, and authentication.

## API Reference

### gRPC

The gRPC service is defined in the `proto/auth_services.proto` file. The service is available on port `50051`.

### REST

The REST API is available on port `8080`.

#### Register

- **POST** `/v1/user/register`

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "password",
  "role": "CUSTOMER"
}
```

**Response:**

```json
{
  "user": {
    "id": "...",
    "email": "user@example.com",
    "role": "CUSTOMER"
  }
}
```

#### Login

- **POST** `/v1/user/login`

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "password"
}
```

**Response:**

```json
{
  "access_token": "...",
  "user": {
    "id": "...",
    "email": "user@example.com",
    "role": "CUSTOMER"
  }
}
```

## Running the Service

To run the service independently, you can use the following command:

```bash
go run main.go
```

You will also need to have a running instance of MongoDB.
