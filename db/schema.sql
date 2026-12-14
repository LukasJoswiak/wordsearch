CREATE TABLE IF NOT EXISTS puzzles (
    id INTEGER PRIMARY KEY,
    url TEXT NOT NULL UNIQUE,
    view_url TEXT NOT NULL UNIQUE,
    data TEXT NOT NULL,
    type INTEGER NOT NULL,
    datetime TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS words (
    id INTEGER PRIMARY KEY,
    word TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS puzzle_words (
    word_id INTEGER NOT NULL REFERENCES words(id),
    puzzle_id INTEGER NOT NULL REFERENCES puzzles(id),
    PRIMARY KEY (word_id, puzzle_id)
);

CREATE INDEX IF NOT EXISTS puzzle_words_by_puzzle ON puzzle_words(puzzle_id);
