-- +goose Up
INSERT INTO users (name, email) VALUES
('Raghavendra', 'raghu@example.com'),
('John Doe', 'john@example.com');

-- +goose Down
DELETE FROM users WHERE email IN ('raghu@example.com', 'john@example.com');
