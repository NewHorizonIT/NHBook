-- +goose Up
ALTER TABLE books
ADD CONSTRAINT books_stock_non_negative CHECK (stock >= 0);

-- +goose Down
ALTER TABLE books DROP CONSTRAINT IF EXISTS books_stock_non_negative;
