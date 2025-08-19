CREATE TABLE IF NOT EXISTS user_profiles (
                                        id SERIAL PRIMARY KEY,
                                        user_chat_id BIGINT NOT NULL UNIQUE,
                                        email TEXT UNIQUE,
                                        password TEXT,
                                        smtp_host TEXT,
                                        smtp_port BIGINT,
                                        receive_email BOOLEAN DEFAULT FALSE
);