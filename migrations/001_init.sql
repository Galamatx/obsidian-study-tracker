CREATE TABLE days (
    date TEXT PRIMARY KEY -- YYYY-MM-DD, такие строки сортируются как даты
);

CREATE TABLE study (
    date    TEXT    NOT NULL REFERENCES days (date) ON DELETE CASCADE,
    subject TEXT    NOT NULL,
    minutes INTEGER NOT NULL CHECK (minutes > 0),
    PRIMARY KEY (date, subject)
);

CREATE TABLE tasks (
    date     TEXT    NOT NULL REFERENCES days (date) ON DELETE CASCADE,
    position INTEGER NOT NULL, -- порядок в заметке
    text     TEXT    NOT NULL,
    done     INTEGER NOT NULL, -- в SQLite нет bool, храним 0 или 1
    PRIMARY KEY (date, position)
);
