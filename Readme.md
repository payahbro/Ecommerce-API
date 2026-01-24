# E-commerce API

A RESTful API for e-commerce platform built with Go, using PostgreSQL as the database and SQLC for type-safe SQL queries.

## Features

- **User Management**: User registration, authentication, and profile management
- **Product Management**: CRUD operations for products
- **Shopping Cart**: Add, update, and remove items from cart
- **Order Management**: Create and manage orders
- **Authentication & Authorization**: JWT-based authentication with middleware protection
- **Request Validation**: Input validation for API requests
- **Logging**: Request logging middleware

## Tech Stack

- **Language**: Go
- **Database**: PostgreSQL
- **Query Builder**: SQLC
- **Authentication**: JWT
- **Router**: fiber

## API Endpoints

### Authetication
- POST /api/auth/register - Register new user
- POST /api/auth/login - User login

### Users
- GET /api/users/:id - Get user by ID
- PUT /api/users/:id - Update user
- DELETE /api/users/:id - Delete user

### Products
- GET /api/products - Get all products
- GET /api/products/:id - Get product by ID
- POST /api/products - Create product (protected)
- PUT /api/products/:id - Update product (protected)
- DELETE /api/products/:id - Delete product (protected)

### Cart
- GET /api/cart - Get user's cart
- POST /api/cart/items - Add item to cart
- PUT /api/cart/items/:id - Update cart item
- DELETE /api/cart/items/:id - Remove item from cart

### Orders
- GET /api/orders - Get user's orders
- GET /api/orders/:id - Get order by ID
- POST /api/orders - Create new order
- PUT /api/orders/:id - Update order status