\c cryptobotdb

CREATE TABLE candles (
    id SERIAL PRIMARY KEY,
    open_price DOUBLE PRECISION,
    close_price DOUBLE PRECISION,
    high_price DOUBLE PRECISION,
    low_price DOUBLE PRECISION,
    volume DOUBLE PRECISION,
    start_time INTEGER,
    symbol TEXT,
    time_range TEXT,
    inserted_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE trades (
    trade_id SERIAL PRIMARY KEY,
    trade_uuid TEXT,
    symbol VARCHAR(50),
    buy_price DOUBLE PRECISION,
    sell_price DOUBLE PRECISION,
    inserted_at TIMESTAMPTZ DEFAULT NOW()
);