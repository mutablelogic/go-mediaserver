-- profile.create
INSERT INTO profile (name, meta, created_at) VALUES (@name, @meta, @now)
RETURNING name, serial, meta, created_at, modified_at;

-- profile.get
SELECT name, serial, meta, created_at, modified_at FROM profile WHERE name = @name;

-- profile.list
SELECT name, serial, meta, created_at, modified_at FROM profile ORDER BY name

-- profile.update
UPDATE profile SET serial = serial + 1, meta = @meta, modified_at = @now
WHERE name = @name AND serial = @serial
RETURNING name, serial, meta, created_at, modified_at;

-- profile.delete
DELETE FROM profile WHERE name = @name AND serial = @serial
RETURNING name, serial, meta, created_at, modified_at;
