CREATE TABLE monsters (
                          id UUID PRIMARY KEY,
                          name TEXT NOT NULL,
                          max_hp INT NOT NULL,
                          ac INT NOT NULL,

                          str INT NOT NULL,
                          dex INT NOT NULL,
                          con INT NOT NULL,
                          int INT NOT NULL,
                          wis INT NOT NULL,
                          cha INT NOT NULL,
                          experience INT NOT NULL DEFAULT 0,

                          description TEXT,
                          created_by TEXT NOT NULL,
                          status TEXT NOT NULL DEFAULT 'private',

                          created_at TIMESTAMP NOT NULL DEFAULT NOW(),
                          updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

