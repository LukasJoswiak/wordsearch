"""Copy the current MySQL schema into a new SQLite file, without modifying MySQL."""

import argparse
from contextlib import closing
import os
from pathlib import Path
import sqlite3
import tempfile


SCHEMA = Path(__file__).resolve().parents[1] / 'db' / 'schema.sql'
TABLES = {
    'puzzles': 'id, url, view_url, data, type, datetime',
    'words': 'id, word',
    'puzzle_words': 'word_id, puzzle_id',
}


def copy_database(source, destination):
    if destination.exists():
        raise FileExistsError(f'Refusing to overwrite {destination}')
    with tempfile.TemporaryDirectory(dir=destination.parent) as tmp:
        path = Path(tmp) / 'import.db'
        path.touch(mode=0o600)
        with closing(sqlite3.connect(path)) as target:
            target.execute('PRAGMA foreign_keys = ON')
            target.executescript(SCHEMA.read_text())
            with target, closing(source.cursor()) as cursor:
                for table, columns in TABLES.items():
                    cursor.execute(f'SELECT COUNT(*) FROM {table}')
                    expected = cursor.fetchone()[0]
                    cursor.execute(f'SELECT {columns} FROM {table}')
                    placeholders = ', '.join('?' for _ in columns.split(','))
                    insert = f'INSERT INTO {table} ({columns}) VALUES ({placeholders})'
                    while True:
                        batch = cursor.fetchmany(1000)
                        if not batch:
                            break
                        target.executemany(insert, batch)
                    actual = target.execute(f'SELECT COUNT(*) FROM {table}').fetchone()[0]
                    if actual != expected:
                        raise ValueError(f'{table}: expected {expected} rows, got {actual}')
                    print(f'{table}: {actual} rows')
            if target.execute('PRAGMA foreign_key_check').fetchone() is not None:
                raise ValueError('Foreign key check failed')
            if target.execute('PRAGMA integrity_check').fetchall() != [('ok',)]:
                raise ValueError('SQLite integrity check failed')
        # Publish only after verification. Unlike rename, link never replaces a file.
        os.link(path, destination)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('destination', type=Path)
    parser.add_argument('--database', default='wordsearch')
    parser.add_argument('--host', default='127.0.0.1')
    args = parser.parse_args()

    import mysql.connector
    with closing(mysql.connector.connect(
        host=args.host, database=args.database, charset='utf8mb4',
        user=os.environ['DB_USER'], password=os.environ['DB_PASSWORD'],
    )) as source:
        source.start_transaction(consistent_snapshot=True, readonly=True)
        copy_database(source, args.destination)
    print(f'Created {args.destination}')


if __name__ == '__main__':
    main()
