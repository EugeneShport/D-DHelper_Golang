
CREATE TABLE scene_instances (
                                 id UUID PRIMARY KEY,

                                 template_id UUID NOT NULL REFERENCES scene_templates(id) ON DELETE CASCADE,

                                 players JSONB NOT NULL DEFAULT '[]'::jsonb,
                                 monsters JSONB NOT NULL DEFAULT '[]'::jsonb,

                                 turn_order JSONB NOT NULL DEFAULT '[]'::jsonb,
                                 current_turn INT NOT NULL DEFAULT 0,
                                 round INT NOT NULL DEFAULT 1,

                                 status instance_status NOT NULL DEFAULT 'active',
                                 сreated_by UUID NOT NULL,
                                 created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
                                 updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
