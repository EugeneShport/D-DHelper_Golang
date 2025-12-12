CREATE TABLE scene_template_monsters (
                                         id UUID PRIMARY KEY,
                                         template_id UUID NOT NULL REFERENCES scene_templates(id) ON DELETE CASCADE,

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

                                         count INT NOT NULL DEFAULT 1 CHECK (count > 0)
);
