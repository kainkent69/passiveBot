-- +goose Up
-- table for making a wallet
CREATE TABLE IF NOT EXISTS inventory (
	id BIGSERIAL  PRIMARY KEY,
	usr BIGINT REFERENCES accounts(id),
	coins BIGINT NOT NULL DEFAULT 0,
	ore  BIGINT NOT NULL DEFAULT 0,
	shards BIGINT NOT NULL DEFAULT 0,
	-- power is the mana
	pow BIGINT NOT NULL DEFAULT 0,
	-- 
	curse BIGINT NOT NULL DEFAULT 0,

	energy BIGINT NOT NULL DEFAULT  5000,
	-- updates
	up  TIMESTAMP NOT NULL DEFAULT NOW(),
	crt  TIMESTAMP NOT NULL DEFAULT NOW()
);


-- +goose Down
DROP TABLE inventory;
