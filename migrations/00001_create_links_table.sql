-- +goose Up
CREATE TABLE links (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    long_url   text UNIQUE       NOT NULL,
    short_code varchar(7) UNIQUE NOT NULL,
    created_at timestamptz       NOT NULL DEFAULT CURRENT_TIMESTAMP
);
GRANT SELECT, INSERT ON TABLE links TO app;

-- +goose Down
DROP TABLE links;