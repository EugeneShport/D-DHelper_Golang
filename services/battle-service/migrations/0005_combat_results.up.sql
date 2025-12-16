
CREATE TABLE combat_results (
                                id UUID PRIMARY KEY,
                                instance_id UUID NOT NULL REFERENCES scene_instances(id) ON DELETE CASCADE,
                                template_id UUID NOT NULL REFERENCES scene_templates(id) ON DELETE CASCADE,

                                created_by UUID NOT NULL,

                                summary JSONB NOT NULL,
                                winner TEXT,

                                created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
