-- +goose Up
-- +goose StatementBegin
CREATE TABLE bid_authentication (
 wire_id BYTEA NOT NULL,
 slot BIGINT NOT NULL,
 observer VARCHAR(256) NOT NULL,
 seen_offset INTEGER NOT NULL,
 signature BYTEA NOT NULL,
 signed_json BYTEA NOT NULL,
 PRIMARY KEY (wire_id, observer)
);
CREATE INDEX bid_authentication_slot_idx ON bid_authentication (slot, wire_id, observer);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE bid_authentication;
-- +goose StatementEnd
