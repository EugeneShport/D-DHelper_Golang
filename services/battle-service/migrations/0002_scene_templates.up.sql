-- 0002_scene_templates.up.sql

CREATE TABLE scene_templates (
                                 id UUID PRIMARY KEY,
                                 name TEXT NOT NULL,
                                 description TEXT,
                                 max_players INT NOT NULL CHECK (max_players > 0),
                                 access_status access_status NOT NULL,

                                 created_by UUID NOT NULL,

                                 created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
                                 updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
