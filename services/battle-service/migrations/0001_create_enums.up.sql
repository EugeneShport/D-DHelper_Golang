
CREATE TYPE access_status AS ENUM ('private', 'public');

CREATE TYPE instance_status AS ENUM ('active', 'paused', 'finished');

CREATE TYPE actor_status AS ENUM (
    'активный',
    'без_сознания',
    'мертвый',
    'сбежал',
    'оглушенный',
    'отравленный',
    'скрытый',
    'невидимый'
    );
