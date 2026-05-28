-- Enable uuid_generate_v4() used by GORM defaults
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Optional alternative uuid generator (gen_random_uuid())
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
