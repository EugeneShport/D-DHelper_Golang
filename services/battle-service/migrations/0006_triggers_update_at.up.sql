-- Обновление поля updated_at автоматически

CREATE OR REPLACE FUNCTION update_timestamp()
    RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_update_scene_templates
    BEFORE UPDATE ON scene_templates
    FOR EACH ROW EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trg_update_scene_instances
    BEFORE UPDATE ON scene_instances
    FOR EACH ROW EXECUTE FUNCTION update_timestamp();
