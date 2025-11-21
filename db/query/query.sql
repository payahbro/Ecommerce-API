-- name: RegisterUser :exec
INSERT INTO users (email, password_hash, full_name, phone)
VALUES ($1, $2, $3, $4);

-- name: LoginUser :one
SELECT id, email, password_hash, full_name FROM users WHERE email = $1 LIMIT 1;

-- name: GetUser :one
SELECT email, full_name, phone, created_at FROM users WHERE id = $1 LIMIT 1;

-- name: GetAllProducts :many
SELECT P.id, P.name, P.description, P.slug, P.price, P.stock_quantity, P.sku, P.image_url, C.id, C.name, C.slug
FROM products AS P
         JOIN categories AS C ON P.category_id = C.id
WHERE P.id > $1
  AND P.name ILIKE '%'||$2||'%'
  AND C.name ILIKE '%'||$3||'%'
  AND P.price >= COALESCE($4::BIGINT, P.price)
  AND P.price <= COALESCE($5::BIGINT, P.price)
ORDER BY P.id
LIMIT $6;

-- name: GetProductSlug :one
SELECT P.id, P.name, P.description, P.slug, P.price, P.stock_quantity, P.sku, P.image_url, C.id, C.name, C.slug
FROM products AS P
         JOIN categories AS C ON P.category_id = C.id
WHERE P.slug = $1
ORDER BY P.id;

-- name: GetProductId :one
SELECT P.id, P.name, P.description, P.slug, P.price, P.stock_quantity, P.sku, P.image_url, C.id, C.name, C.slug
FROM products AS P
         JOIN categories AS C ON P.category_id = C.id
WHERE P.id = $1
ORDER BY P.id;

-- name: GetProductStock :one
SELECT stock_quantity, price
FROM products
WHERE id=$1 AND is_active=true;

-- name: GetCart :one
SELECT id FROM carts WHERE user_id=$1;

-- name: InsertCart :one
INSERT INTO carts (user_id)
VALUES ($1)
RETURNING id;

-- name: GetCartItem :one
SELECT id FROM cart_items
WHERE product_id=$1 AND cart_id=$2
FOR UPDATE;

-- name: UpdateProductCart :exec
UPDATE cart_items
SET quantity=quantity+$1, updated_at = now()
WHERE id=$2;

-- name: InsertProductCart :exec
INSERT INTO cart_items(cart_id, product_id, quantity, unit_price)
    VALUES ($1, $2, $3, $4);

-- name: GetCartAllItems :many
SELECT C.id as cart,
       P.id as product_id,
       P.name AS product_name,
       CI.quantity,
       CI.unit_price,
       (CI.unit_price * CI.quantity) AS total_price
FROM carts AS C
         JOIN cart_items AS CI ON C.id = CI.cart_id
         JOIN products AS P ON ci.product_id = P.id
WHERE C.user_id = $1;

-- name: TotalAmount :one
SELECT sum(Ci.unit_price*CI.quantity) AS total_amount
FROM carts AS C
         JOIN cart_items AS CI ON C.id = CI.cart_id
WHERE C.user_id = $1;

-- name: UpdateCartItem :one
UPDATE cart_items
SET quantity = $1, updated_at=now()
WHERE cart_id=$2 AND product_id=$3
RETURNING cart_id, product_id, quantity, updated_at;

-- name: DeleteCartItem :exec
DELETE FROM cart_items
WHERE cart_id=$1 AND product_id=$2;

-- name: GetCartItemByUserIdForOrder :many
SELECT
    ci.id AS cart_item_id,
    ci.cart_id,
    ci.product_id,
    ci.quantity,
    p.name AS product_name,
    p.price AS unit_price
FROM cart_items as ci
         JOIN carts as C ON ci.cart_id = c.id
         JOIN products as P ON ci.product_id = p.id
WHERE c.user_id = $1;

-- name: GetProductForUpdate :one
SELECT id, name, stock_quantity, price
FROM products
WHERE id = $1 FOR UPDATE;

-- name: CreateOrder :one
INSERT INTO orders (user_id, order_number, total_amount, shipping_address)
VALUES ($1, $2, $3, $4)
RETURNING id, order_number, status, total_amount, shipping_address, created_at;

-- name: CreateOrderItem :one
INSERT INTO order_items (order_id, product_id, product_name, quantity, unit_price, total_price)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: UpdateProductStock :exec
UPDATE products
SET stock_quantity = stock_quantity - $1
WHERE id = $2;

-- name: ClearCartItem :exec
DELETE FROM cart_items
WHERE cart_id = $1;

-- name: GetOrder :many
SELECT id, order_number, shipping_address, created_at, status, total_amount
FROM orders
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: GetOrderDetails :many
SELECT
    o.id,
    o.order_number,
    o.status,
    o.total_amount,
    o.shipping_address,
    o.notes,
    o.created_at,
    oi.product_id,
    oi.product_name,
    oi.quantity,
    oi.unit_price,
    oi.total_price
FROM orders AS o
         JOIN order_items AS oi ON o.id = oi.order_id
WHERE o.id = $1 AND o.user_id = $2;

