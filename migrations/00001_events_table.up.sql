-- +goose Up
CREATE TABLE events (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    date DATE NOT NULL,
    title VARCHAR(255) NOT NULL,
    text TEXT NOT NULL
);

-- +goose Down
DROP TABLE events;