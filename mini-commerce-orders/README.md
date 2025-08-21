# Orders Service

This service manages product orders.

## API Reference

### gRPC

The gRPC service is defined in the `proto/order_services.proto` file. The service is available on port `50052`.

### REST

The REST API is available on port `8081`.

#### Create Order

- **POST** `/v1/orders`

**Request Body:**

```json
{
  "product_id": "...",
  "quantity": 1,
  "access_token": "..."
}
```

**Response:**

```json
{
  "order": {
    "id": "...",
    "product_id": "...",
    "user_id": "...",
    "quantity": 1,
    "total_cost": ...
  }
}
```

#### Get Orders

- **GET** `/v1/orders`

**Query Parameters:**

- `access_token`: The user's access token.

**Response:**

```json
{
  "orders": [
    {
      "id": "...",
      "product_id": "...",
      "user_id": "...",
      "quantity": 1,
      "total_cost": ...
    }
  ]
}
```

## Running the Service

To run the service independently, you can use the following command:

```bash
go run main.go
```

You will also need to have running instances of the Auth service, Products service, and MongoDB.
