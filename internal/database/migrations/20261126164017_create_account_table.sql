-- +goose Up
CREATE TABLE account (
    id INT NOT NULL PRIMARY KEY AUTO_INCREMENT,
    login VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS account;
