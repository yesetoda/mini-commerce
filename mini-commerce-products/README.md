# Products Service

This service manages products.

## API Reference

### gRPC

The gRPC service is defined in the `proto/product_services.proto` file. The service is available on port `50053`.

### REST

The REST API is available on port `8082`.

#### Get Products

- **GET** `/v1/products`

**Query Parameters:**

- `product_id`: The ID of the product to retrieve.
- `merchant_id`: The ID of the merchant to retrieve products for.
- `category`: The category of products to retrieve.
- `name`: The name of the product to retrieve.

**Response:**

```json
{
  "products": [
    {
      "id": "...",
      "name": "...",
      "description": "...",
      "price": ...,
      "category": "...",
      "merchant_id": "..."
    }
  ]
}
```

#### Create Product

- **POST** `/v1/products`

**Request Body:**

```json
{
  "name": "...",
  "description": "...",
  "price": ...,
  "category": "...",
  "access_token": "..."
}
```

**Response:**

```json
{
  "product": {
    "id": "...",
    "name": "...",
    "description": "...",
    "price": ...,
    "category": "...",
    "merchant_id": "..."
  }
}
```

#### Update Product

- **PATCH** `/v1/products/{product_id}`

**Request Body:**

```json
{
  "name": "...",
  "description": "...",
  "price": ...,
  "category": "...",
  "access_token": "..."
}
```

**Response:**

```json
{
  "product": {
    "id": "...",
    "name": "...",
    "description": "...",
    "price": ...,
    "category": "...",
    "merchant_id": "..."
  }
}
```

#### Delete Product

- **DELETE** `/v1/products/{product_id}`

**Query Parameters:**

- `access_token`: The user's access token.

**Response:**

```json
{
  "message": "Product deleted successfully"
}
```

## Running the Service

To run the service independently, you can use the following command:

```bash
go run main.go
```

You will also need to have running instances of the Auth service and MongoDB.
