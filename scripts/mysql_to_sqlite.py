"""Copy the current MySQL schema into a new SQLite file, without modifying MySQL."""

import argparse
from contextlib import closing
import csv
from datetime import datetime
import os
from pathlib import Path
import secrets
import sqlite3
import tempfile


SCHEMA = Path(__file__).resolve().parents[1] / 'db' / 'schema.sql'
TABLES = {
    'puzzles': 'id, url, view_url, data, type, datetime',
    'words': 'id, word',
    'puzzle_words': 'word_id, puzzle_id',
}


def batches(cursor):
    while batch := cursor.fetchmany(1000):
        yield batch


def plan_urls(cursor, target, keep_edit_ids, keep_view_ids):
    # Reserve even URLs belonging to rows we haven't copied yet. Use temporary
    # SQLite indexes instead of keeping every puzzle and URL in Python memory.
    target.execute('CREATE TEMP TABLE original (id INTEGER PRIMARY KEY, '
                   'url TEXT NOT NULL, view_url TEXT NOT NULL)')
    cursor.execute('SELECT id, url, view_url FROM puzzles ORDER BY id')
    for batch in batches(cursor):
        target.executemany('INSERT INTO original VALUES (?, ?, ?)', batch)

    changes = {'url': {}, 'view_url': {}}
    for field, keep_ids in [('url', keep_edit_ids), ('view_url', keep_view_ids)]:
        target.execute(f'CREATE INDEX temp.by_{field} ON original ({field})')
        remaining = set(keep_ids)
        groups = target.execute(f'SELECT group_concat(id) FROM original '
                                f'GROUP BY {field} HAVING count(*) > 1')
        for (members,) in groups:
            ids = sorted(map(int, members.split(',')))
            selected = remaining.intersection(ids)
            # Keep the lowest ID for both URL types unless explicitly overridden.
            if len(selected) > 1:
                raise ValueError(f'Conflicting keeper IDs for {field}: {sorted(selected)}')
            owner = next(iter(selected), ids[0])
            remaining.discard(owner)
            for puzzle_id in ids:
                if puzzle_id != owner:
                    changes[field][puzzle_id] = owner
        if remaining:
            raise ValueError(f'Invalid or conflicting keeper IDs for {field}: {sorted(remaining)}')
    return changes


def puzzle_rows(batch, target, changes, report):
    for puzzle_id, url, view_url, data, kind, created in batch:
        urls = {'url': url, 'view_url': view_url}
        for field, old in urls.items():
            owner = changes[field].get(puzzle_id)
            if owner is None:
                continue
            # Keep the application's ten-digit format. The second lookup covers
            # newly assigned URLs from earlier rows, including this batch.
            while True:
                new = str(1_000_000_000 + secrets.randbelow(9_000_000_000))
                if not target.execute(f'SELECT 1 FROM original WHERE {field} = ? '
                                      f'UNION ALL SELECT 1 FROM puzzles WHERE {field} = ? LIMIT 1',
                                      (new, new)).fetchone():
                    break
            urls[field] = new
            report.writerow([puzzle_id, field, owner, old, new])
        if isinstance(created, datetime):
            created = created.isoformat(sep=' ')
        yield puzzle_id, urls['url'], urls['view_url'], data, kind, created


def copy_associations(cursor, target):
    # Keep one result per source row, including orphans, for reconciliation.
    cursor.execute('''SELECT w.id, p.id FROM puzzle_words pw
                      LEFT JOIN words w ON w.id = pw.word_id
                      LEFT JOIN puzzles p ON p.id = pw.puzzle_id''')
    orphaned = duplicates = 0
    for batch in batches(cursor):
        valid = [(w, p) for w, p in batch if w is not None and p is not None]
        orphaned += len(batch) - len(valid)
        before = target.total_changes
        target.executemany('''INSERT INTO puzzle_words (word_id, puzzle_id) VALUES (?, ?)
                              ON CONFLICT(word_id, puzzle_id) DO NOTHING''', valid)
        duplicates += len(valid) - (target.total_changes - before)
    print(f'puzzle_words: skipped {orphaned} orphaned and {duplicates} duplicate associations')
    return orphaned + duplicates


def copy_database(source, destination, keep_edit_ids=(), keep_view_ids=()):
    report_path = destination.with_name(destination.name + '.urls.csv')
    for output in (destination, report_path):
        if output.exists():
            raise FileExistsError(f'Refusing to overwrite {output}')
    with tempfile.TemporaryDirectory(dir=destination.parent) as tmp:
        path = Path(tmp) / 'import.db'
        report_file = Path(tmp) / 'urls.csv'
        path.touch(mode=0o600)
        report_file.touch(mode=0o600)
        with closing(sqlite3.connect(path)) as target, report_file.open('w', newline='') as stream:
            report = csv.writer(stream)
            report.writerow(['puzzle_id', 'field', 'retained_by_id', 'old_url', 'new_url'])
            target.execute('PRAGMA foreign_keys = ON')
            target.executescript(SCHEMA.read_text())
            with target, closing(source.cursor()) as cursor:
                changes = plan_urls(cursor, target, keep_edit_ids, keep_view_ids)
                for table, columns in TABLES.items():
                    cursor.execute(f'SELECT COUNT(*) FROM {table}')
                    expected = cursor.fetchone()[0]
                    if table == 'puzzle_words':
                        expected -= copy_associations(cursor, target)
                    else:
                        cursor.execute(f'SELECT {columns} FROM {table} ORDER BY id')
                        placeholders = ', '.join('?' for _ in columns.split(','))
                        insert = f'INSERT INTO {table} ({columns}) VALUES ({placeholders})'
                        for batch in batches(cursor):
                            if table == 'puzzles':
                                batch = puzzle_rows(batch, target, changes, report)
                            target.executemany(insert, batch)
                    actual = target.execute(f'SELECT COUNT(*) FROM {table}').fetchone()[0]
                    if actual != expected:
                        raise ValueError(f'{table}: expected {expected} rows, got {actual}')
                    print(f'{table}: {actual} rows')
            if target.execute('PRAGMA foreign_key_check').fetchone() is not None:
                raise ValueError('Foreign key check failed')
            if target.execute('PRAGMA integrity_check').fetchall() != [('ok',)]:
                raise ValueError('SQLite integrity check failed')
        # Publish verified files without overwriting either destination.
        os.link(report_file, report_path)
        try:
            os.link(path, destination)
        except OSError:
            report_path.unlink()
            raise
        print(f"Replaced {len(changes['url'])} edit and {len(changes['view_url'])} view URLs")
        print(f'Private mapping report: {report_path}')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('destination', type=Path)
    parser.add_argument('--database', default='wordsearch')
    parser.add_argument('--host', default='127.0.0.1')
    parser.add_argument('--keep-edit-id', type=int, action='append', default=[],
                        help='Puzzle ID retaining a duplicate edit URL (default: lowest ID per group)')
    parser.add_argument('--keep-view-id', type=int, action='append', default=[],
                        help='Puzzle ID retaining a duplicate view URL (default: lowest ID per group)')
    args = parser.parse_args()

    import mysql.connector
    # Drain unread rows when closing a cursor after an insert error, so the
    # connector's cleanup does not mask the underlying SQLite exception.
    with closing(mysql.connector.connect(
        host=args.host, database=args.database, charset='utf8mb4', consume_results=True,
        user=os.environ['DB_USER'], password=os.environ['DB_PASSWORD'],
    )) as source:
        source.start_transaction(consistent_snapshot=True, readonly=True)
        copy_database(source, args.destination, args.keep_edit_id, args.keep_view_id)
    print(f'Created {args.destination}')


if __name__ == '__main__':
    main()
