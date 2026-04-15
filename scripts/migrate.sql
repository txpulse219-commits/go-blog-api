CREATE TABLE users(
 id SERIAL PRIMARY KEY,
 email TEXT,
 password TEXT
);

CREATE TABLE products(
 id SERIAL PRIMARY KEY,
 name TEXT,
 price FLOAT
);

CREATE TABLE orders(
 id SERIAL PRIMARY KEY,
 user_id INT,
 product_id INT
);