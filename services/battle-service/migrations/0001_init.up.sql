CREATE TABLE scenes (
                        id UUID PRIMARY KEY,
                        name TEXT NOT NULL,
                        description TEXT,
                        status TEXT NOT NULL,
                        current_turn_index INT NOT NULL,
                        round_number INT NOT NULL,
                        player_count INT NOT NULL,
                        experience INT NOT NULL,
                        access_status VARCHAR(10) NOT NULL DEFAULT 'private',
                        created_by UUID NOT NULL,
                        created_at TIMESTAMP NOT NULL DEFAULT NOW(),
                        updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE scene_participants (
                        id UUID PRIMARY KEY,
                        scene_id UUID REFERENCES scenes(id) ON DELETE CASCADE,
                        participant_type TEXT NOT NULL,
                        monster_sheet_id UUID,
                        player_name TEXT,
                        damage_taken INT NOT NULL DEFAULT 0,
                        temporary_hp INT NOT NULL DEFAULT 0,
                        initiative_order INT NOT NULL,
                        initiative_mod INT NOT NULL,
                        status_effects text[] NOT NULL DEFAULT '{}'
);

