\c cryptobotdb

CREATE TABLE candles (
    id SERIAL PRIMARY KEY,
    open_price DOUBLE PRECISION,
    close_price DOUBLE PRECISION,
    start_time INTEGER,
    symbol TEXT,
    inserted_at TIMESTAMPTZ DEFAULT NOW()
);