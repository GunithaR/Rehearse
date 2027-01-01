CREATE TABLE customers (
    id    bigint PRIMARY KEY,
    email text NOT NULL UNIQUE
);

CREATE TABLE products (
    id          bigint PRIMARY KEY,
    name        text NOT NULL,
    price_cents integer NOT NULL
);

CREATE TABLE orders (
    id          bigint PRIMARY KEY,
    customer_id bigint NOT NULL REFERENCES customers (id),
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
    order_id   bigint NOT NULL REFERENCES orders (id),
    product_id bigint NOT NULL REFERENCES products (id),
    quantity   integer NOT NULL,
    PRIMARY KEY (order_id, product_id)
);
