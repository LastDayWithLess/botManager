-- +goose Up
CREATE TABLE IF NOT EXISTS types_products (
    id SERIAL PRIMARY KEY,
    type TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS photos (
    id SERIAL PRIMARY KEY,
    photo TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    type_product_id INT NOT NULL REFERENCES types_products(id) ON DELETE CASCADE,
    photo_id INT NOT NULL REFERENCES photos(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    price_diller DECIMAL(10,2) NOT NULL,
    price_retail DECIMAL(10,2) NOT NULL,
    quantity INT NOT NULL
);

CREATE INDEX idx_products_type ON products(type_product_id);
CREATE INDEX idx_products_name ON products(name);

-- +goose Down
DROP INDEX IF EXISTS idx_products_type;
DROP INDEX IF EXISTS idx_products_name;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS types_products;
DROP TABLE IF EXISTS photos;
