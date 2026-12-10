-- +goose Up
-- +goose StatementBegin
CREATE TABLE native_ptc_observations (
 wire_id BYTEA NOT NULL,
 block_root BYTEA NOT NULL,
 slot BIGINT NOT NULL,
 validator_index BIGINT NOT NULL,
 observer VARCHAR(256) NOT NULL,
 seen_offset INTEGER NOT NULL,
 signed_json BYTEA NOT NULL,
 PRIMARY KEY (wire_id, observer)
);
CREATE INDEX native_ptc_observations_root_idx ON native_ptc_observations (block_root, slot, wire_id, observer);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE native_ptc_observations;
-- +goose StatementEnd
