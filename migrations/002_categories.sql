CREATE TABLE categories (
    key        TEXT PRIMARY KEY,
    label      TEXT NOT NULL,
    direction  TEXT NOT NULL CHECK (direction IN ('out', 'in')),
    color      TEXT NOT NULL,
    sort_order INTEGER NOT NULL
);

-- Key kategori kini unik. Pemasukan "Lainnya" dulu berbagi key dengan pengeluaran "Lainnya".
UPDATE expenses SET category = 'lainnya-masuk' WHERE direction = 'in' AND category = 'lainnya';

INSERT INTO categories (key, label, direction, color, sort_order) VALUES
    ('makan',         'Makan',        'out', 'makan',        1),
    ('transportasi',  'Transportasi', 'out', 'transportasi', 2),
    ('belanja',       'Belanja',      'out', 'belanja',      3),
    ('tagihan',       'Tagihan',      'out', 'tagihan',      4),
    ('hiburan',       'Hiburan',      'out', 'hiburan',      5),
    ('lainnya',       'Lainnya',      'out', 'lainnya',      6),
    ('gaji',          'Gaji',         'in',  'hijau',        7),
    ('lainnya-masuk', 'Lainnya',      'in',  'lainnya',      8);
