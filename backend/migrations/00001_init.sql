-- +goose Up
CREATE TABLE rooms (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         TEXT NOT NULL,
    secret_token TEXT NOT NULL UNIQUE
);

CREATE TABLE members (
    id      BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_id BIGINT NOT NULL REFERENCES rooms (id),
    name    TEXT NOT NULL,
    UNIQUE (room_id, name)
);

-- +goose Down
DROP TABLE members;
DROP TABLE rooms;